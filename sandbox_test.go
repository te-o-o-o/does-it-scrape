package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The real path from a recipe to a verdict, with a stand-in for docker: no VM,
// no scraper, no network.

const fakeDocker = `#!/bin/sh
echo "$*" >> "$HOME/calls"
case "$1 $2" in
"image inspect") [ -e "$HOME/installed" ] ;;
"image ls") cat "$HOME/images" ;;
"build "*) [ ! -e "$HOME/nobuild" ] && touch "$HOME/installed" ;;
"run "*) . "$HOME/run" ;;
esac
`

type fake struct {
	t    *testing.T
	home string
}

// project moves the test to a small project of its own: one tool, v1.0, with
// published results on a control page and on x.
func project(t *testing.T) fake {
	t.Helper()
	dir, home, bin := t.TempDir(), t.TempDir(), t.TempDir()
	was, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(was) })
	t.Setenv("HOME", home)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	oldPause, oldTimeout := pause, checkTimeout
	pause = 0
	t.Cleanup(func() { pause, checkTimeout = oldPause, oldTimeout })

	latest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/releases/latest" {
			http.Redirect(w, r, "/releases/tag/v2.0", http.StatusFound)
		}
	}))
	t.Cleanup(latest.Close)

	f := fake{t, home}
	f.write(filepath.Join(bin, "docker"), fakeDocker)
	f.write("sandbox.sh", "#!/bin/sh\n")
	f.write(filepath.Join(home, ".colima", "does-it-scrape", "keep"), "")
	f.write("README.md", "- **demo** v1.0 reads pages\n")
	f.write("web/index.html", "<script>const DATA = "+dataSlot+";</script>")
	f.write("web/cards.json", `{"counted": "2026-12-29"}`)
	f.write("web/cards/demo.json", `{"stars": 1}`)
	f.write("sites.json", `{"control": {"name": "Control", "checks": {"page": ["teapot", "coffee"]}}, "x": {"name": "X", "checks": {"post": ["hello"]}}}`)
	f.write("tools/demo/recipe.json", `{"repo": "`+latest.URL+`", "version": "v1.0", "sites": {
		"control": {"page": ["demo", "https://control.test/"]}, "x": {"post": ["demo", "https://x.com/a"]}}}`)
	for _, id := range []string{"control", "x"} {
		r := result{Tool: "demo", Version: "v1.0", Site: id, Date: time.Now().UTC().Format(time.RFC3339), Verdict: "works"}
		if err := save([]result{r}); err != nil {
			t.Fatal(err)
		}
	}
	f.runs(`echo "teapot coffee hello"`)
	return f
}

func (f fake) write(path, text string) {
	f.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
		f.t.Fatal(err)
	}
}

// runs sets what a container does, in shell.
func (f fake) runs(script string) { f.t.Helper(); f.write(filepath.Join(f.home, "run"), script+"\n") }

func (f fake) calls() string {
	b, _ := os.ReadFile(filepath.Join(f.home, "calls"))
	return string(b)
}

func (f fake) reads(path string) string {
	f.t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		f.t.Fatal(err)
	}
	return string(b)
}

func TestOutputIsCapped(t *testing.T) {
	f := project(t)
	f.runs(`echo start; head -c 30000000 /dev/zero; echo late >&2`)
	var out bytes.Buffer
	if err := docker(context.Background(), &out, "run", "x"); err != nil {
		t.Fatal("too much output must not look like a crash:", err)
	}
	if out.Len() != maxOutput || !strings.HasPrefix(out.String(), "start\n") {
		t.Errorf("kept %d bytes, want the first %d", out.Len(), maxOutput)
	}
}

func TestTry(t *testing.T) {
	f := project(t)
	cmds := map[string][]string{"page": {"demo", "https://control.test/"}}
	facts := site{Checks: map[string][]string{"page": {"teapot", "coffee"}}}
	var kept string
	send := func(script string) attempt {
		f.runs(script)
		return try(context.Background(), "dis/demo:v1.0", "control", cmds, facts, func(_ string, page, messages []byte) { kept = string(page) + string(messages) })
	}
	for script, want := range map[string]attempt{
		"echo Teapot; echo COFFEE >&2":    {Outcome: "pass"},
		"echo teapot":                     {Outcome: "partial", Missing: []string{"page: coffee"}},
		"echo Prove your humanity":        {Outcome: "missing", Missing: []string{"page: teapot", "page: coffee"}, Wall: wall("Prove your humanity")},
		"echo teapot coffee; exit 3":      {Outcome: "error"},
		"echo 'Just a moment...'; exit 1": {Outcome: "error", Wall: wall("Just a moment...")},
	} {
		got := send(script)
		if got.Outcome != want.Outcome || got.Wall != want.Wall || want.Missing != nil && !slices.Equal(got.Missing, want.Missing) {
			t.Errorf("%s: got %+v, want %+v", script, got, want)
		}
		if got.Bytes != len(kept) || kept == "" {
			t.Errorf("%s: %d bytes counted, %q kept", script, got.Bytes, kept)
		}
	}
	for _, flag := range []string{"--rm", "--cap-drop ALL", "--security-opt no-new-privileges", "--memory 2g", "--pids-limit 256"} {
		if !strings.Contains(f.calls(), flag) {
			t.Errorf("a scraper ran without %s", flag)
		}
	}

	checkTimeout = 300 * time.Millisecond
	if got := send("exec sleep 20"); got.Outcome != "timeout" {
		t.Errorf("too slow: got %+v", got)
	}
	last := strings.Split(strings.TrimSpace(f.calls()), "\n")
	name := regexp.MustCompile(`--name (\S+)`).FindStringSubmatch(last[len(last)-2])
	if name == nil || last[len(last)-1] != "rm -f "+name[1] {
		t.Errorf("a container that is too slow must be removed: %q", last[len(last)-2:])
	}
}

// A search nobody could confirm says nothing about the tool.
func TestSearchIsConfirmed(t *testing.T) {
	f := project(t)
	was := searchable["youtube"]
	t.Cleanup(func() { searchable["youtube"] = was })
	title, down := "Real title", error(nil)
	searchable["youtube"] = lookup{was.url, func(string) (string, error) { return title, down }}
	f.runs(`echo "Real title https://www.youtube.com/watch?v=aaaaaaaaaaa"`)
	rec := recipe{Version: "v1.0", Sites: map[string]map[string][]string{"youtube": {searchCheck: {"demo", recipeTopic}}}}
	run := func() ([]result, error) { return series("demo", rec, []string{"youtube"}, 2, false) }

	if rs, err := run(); err != nil || len(rs) != 1 || rs[0].Verdict != "works" {
		t.Errorf("confirmed: %+v, %v", rs, err)
	}
	title = "Another title"
	if rs, err := run(); err != nil || len(rs) != 1 || rs[0].Verdict != "broken" {
		t.Errorf("invented result: %+v, %v", rs, err)
	}
	down = errors.New("no answer")
	if rs, err := run(); err == nil || len(rs) != 0 {
		t.Errorf("the site could not be asked, so there must be no result: %+v", rs)
	}
}

func TestUpdatePublishes(t *testing.T) {
	f := project(t)
	if err := updateTool("demo"); err != nil {
		t.Fatal(err)
	}
	var r result
	if err := readJSON("results/demo/v2.0/x.json", &r); err != nil || r.Verdict != "works" || len(r.Attempts) != minAttempts {
		t.Errorf("new result: %+v, %v", r, err)
	}
	if !strings.Contains(f.reads("tools/demo/recipe.json"), `"version": "v2.0"`) || !strings.Contains(f.reads("README.md"), "**demo** v2.0 ") {
		t.Error("the recipe and the README must follow the new version")
	}
	if !strings.Contains(f.reads("index.html"), `"version":"v2.0"`) {
		t.Error("the page must show the new version")
	}
	before := f.calls()
	if err := updateTool("demo"); err != nil || f.calls() != before {
		t.Errorf("nothing is new, so nothing must run (%v)", err)
	}
}

func TestUpdateWaitsForReview(t *testing.T) {
	f := project(t)
	// v2.0 is turned away by x, v1.0 still reads it.
	f.runs(`case "$*" in *v2.0*x.com*) echo Prove your humanity ;; *) echo teapot coffee hello ;; esac`)
	if err := updateTool("demo"); err != nil {
		t.Fatal(err)
	}
	var rev review
	if err := readJSON(pendingPath("demo"), &rev); err != nil {
		t.Fatal(err)
	}
	if len(rev.Changes) != 1 || !strings.Contains(rev.Changes[0], "x: works -> blocked") || !strings.Contains(rev.Changes[0], "the new version changed it") {
		t.Errorf("changes: %q", rev.Changes)
	}
	if _, err := os.Stat("results/demo/v2.0"); err == nil || !strings.Contains(f.reads("tools/demo/recipe.json"), "v1.0") {
		t.Error("a changed verdict must not be published before a review")
	}
	before := f.calls()
	if err := updateTool("demo"); err != nil || f.calls() != before {
		t.Errorf("a tool that waits for a review must not run again (%v)", err)
	}
	if err := approve("demo"); err != nil {
		t.Fatal(err)
	}
	var r result
	if err := readJSON("results/demo/v2.0/x.json", &r); err != nil || r.Verdict != "blocked" {
		t.Errorf("approved result: %+v, %v", r, err)
	}
	if _, err := os.Stat(pendingPath("demo")); err == nil {
		t.Error("an approved review must be gone")
	}
}

func TestUpdateKeepsOldResults(t *testing.T) {
	for name, breaks := range map[string]func(fake){
		"control page fails": func(f fake) { f.runs("echo nothing") },
		"install fails":      func(f fake) { f.write(filepath.Join(f.home, "nobuild"), "") },
	} {
		t.Run(name, func(t *testing.T) {
			f := project(t)
			breaks(f)
			if err := updateTool("demo"); err == nil || !strings.Contains(err.Error(), "old results kept") {
				t.Errorf("got %v", err)
			}
			for _, path := range []string{"results/demo/v2.0", pendingPath("demo")} {
				if _, err := os.Stat(path); err == nil {
					t.Errorf("%s must not exist", path)
				}
			}
		})
	}
}

func TestRunTrial(t *testing.T) {
	f := project(t)
	send := func(link string) trial {
		t.Helper()
		got, err := runTrial(context.Background(), "demo", link, "", func(string) {})
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := send("https://control.test/"); !got.Judged || got.problem() != "" {
		t.Errorf("our own page: %+v", got)
	}
	f.runs(`echo "An ad from the scraper" >&2; echo "All about teapots, how to pour the tea and how to keep it warm for many hours"`)
	if got := send("https://example.com/teapots"); got.problem() != "" || got.Unsure || strings.Contains(got.Text, "ad from") {
		t.Errorf("the page must be judged without what the scraper says: %+v", got)
	}
	f.runs(`echo "INFO: Fetched (403)" >&2; echo "All about teapots, how to pour the tea and how to keep it warm for many hours"`)
	if got := send("https://example.com/teapots"); got.problem() == "" {
		t.Error("a refusal in the scraper's messages must count")
	}
	f.runs(`printf 'Just a moment...\033[31m\007'`)
	got := send("https://example.com/")
	if got.Judged || got.problem() == "" || strings.ContainsAny(got.Text, "\x1b\x07") {
		t.Errorf("a refusal on a page we don't know: %+v", got)
	}
	if !strings.Contains(f.calls(), "demo https://example.com/") {
		t.Error("the visitor's link never reached the scraper")
	}
}

func TestCleanup(t *testing.T) {
	f := project(t)
	f.write(filepath.Join(f.home, "images"), "dis/demo:v1.0\ndis/demo:v0.9\n")
	vm, err := vmDir()
	if err != nil {
		t.Fatal(err)
	}
	unlock, err := lock(vm, syscall.LOCK_SH)
	if err != nil {
		t.Fatal(err)
	}
	if err := cleanup(); err != nil || strings.Contains(f.calls(), " rm ") {
		t.Errorf("nothing must go while a test runs (%v): %s", err, f.calls())
	}
	unlock()
	if err := cleanup(); err != nil || !strings.Contains(f.calls(), "image rm dis/demo:v0.9\n") {
		t.Errorf("only the old image must go (%v): %s", err, f.calls())
	}
}
