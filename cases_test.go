package main

import (
	"strings"
	"testing"
)

const threeCases = `{
	"control": {"name": "Control", "checks": {"page": ["teapot", "coffee"]}},
	"x": {"name": "X", "checks": {"post": ["hello"], "comments": ["hello"]}, "links": {"comments": "/c/\\d+"},
		"cases": [{"id": "post", "name": "Read a post"}, {"id": "comments", "name": "Read its comments"}, {"id": "list", "name": "List posts"}]}}`

func withCases(t *testing.T) fake {
	t.Helper()
	f := project(t)
	f.write("sites.json", threeCases)
	f.write("tools/demo/recipe.json", strings.Replace(f.reads("tools/demo/recipe.json"), `"sites"`,
		`"cases": {"x": {"comments": ["demo", "https://x.com/a", "--comments"], "list": []}}, "sites"`, 1))
	return f
}

// A hard case that fails must never change the verdict of its site.
func TestCasesHaveTheirOwnVerdict(t *testing.T) {
	f := withCases(t)
	f.runs(`echo "hello /c/1 /c/2 /c/2"`) // the same comment twice is one comment
	if err := run([]string{"run", "demo", "-site", "x", "-cases"}); err != nil {
		t.Fatal(err)
	}
	var post, comments result
	if err := readJSON("results/demo/v1.0/x.json", &post); err != nil || post.Verdict != "works" || post.Case != "" {
		t.Errorf("site: %+v, %v", post, err)
	}
	if err := readJSON("results/demo/v1.0/x.comments.json", &comments); err != nil || comments.Verdict != "incomplete" || comments.Case != "comments" {
		t.Errorf("case: %+v, %v", comments, err)
	}
	if got := strings.Join(comments.Attempts[0].Missing, ""); got != "comments: "+severalLinks {
		t.Errorf("missing: %q", got)
	}

	data, err := loadPage()
	if err != nil {
		t.Fatal(err)
	}
	c := data.Tools[0].Cases["x"]
	if len(c) != 3 || c[0].Result == nil || c[1].Result == nil || c[1].Result.Verdict != "incomplete" || !strings.Contains(c[1].Command, "--comments") {
		t.Fatalf("cases on the page: %+v", c)
	}
	if c[0].NotMeant || c[1].NotMeant || !c[2].NotMeant || c[2].Result != nil {
		t.Errorf("only the empty command is a case the tool was never made for: %+v", c)
	}
}

func TestRunChoosesCases(t *testing.T) {
	for args, want := range map[string]int{"": 2, "-cases": 3, "-site x": 1, "-site x -cases": 2, "-site x.comments": 1} {
		f := withCases(t)
		f.runs(`echo "hello teapot coffee /c/1 \/c\/2 /c/3"`)
		if err := run(append([]string{"run", "demo", "-n", "1"}, strings.Fields(args)...)); err != nil {
			t.Fatal(err)
		}
		if got := strings.Count(f.calls(), "run --rm"); got != want {
			t.Errorf("run %s: %d containers, want %d", args, got, want)
		}
	}
	withCases(t)
	if err := run([]string{"run", "demo", "-site", "x.list"}); err == nil {
		t.Error("a case the tool was never made for must not run")
	}
}

// A new version must test the published cases again, or they would leave the page.
func TestUpdateKeepsCases(t *testing.T) {
	f := withCases(t)
	f.runs(`echo "hello teapot coffee /c/1 /c/2 /c/3"`)
	if err := run([]string{"run", "demo", "-site", "x.comments"}); err != nil {
		t.Fatal(err)
	}
	if err := updateTool("demo"); err != nil {
		t.Fatal(err)
	}
	var r result
	if err := readJSON("results/demo/v2.0/x.comments.json", &r); err != nil || r.Verdict != "works" {
		t.Errorf("%+v, %v", r, err)
	}
}

// Every case we show must be in sites.json, with something to look for.
func TestCasesAreKnown(t *testing.T) {
	data, err := loadPage()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range data.Sites {
		for _, c := range s.Cases {
			if c.Name == "" || len(s.wants(c.ID)) == 0 {
				t.Errorf("%s: case %q has no name or nothing to look for", s.ID, c.ID)
			}
		}
	}
}
