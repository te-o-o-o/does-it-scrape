package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A part the tool chose for itself can break a site: the review must say so.
func TestUpdateNotesParts(t *testing.T) {
	f := project(t)
	f.write("tools/demo/recipe.json", strings.Replace(strings.Replace(f.reads("tools/demo/recipe.json"), `"v1.0"`, `"v2.0"`, 1), `"sites"`, `"parts": ["versions"], "sites"`, 1))
	long := time.Now().Add(-2 * staleAfter).UTC().Format(time.RFC3339)
	for _, id := range []string{"control", "x"} {
		if err := save([]result{{Tool: "demo", Version: "v2.0", Site: id, Date: long, Verdict: "works", Parts: map[string]string{"yt-dlp": "1", "python": "3"}}}); err != nil {
			t.Fatal(err)
		}
	}
	f.write(filepath.Join(f.home, "installed"), "") // even so, it must be installed again
	f.runs(`case "$*" in *versions) echo yt-dlp 2; echo python 3 ;; *x.com*) echo Prove your humanity ;; *) echo teapot coffee ;; esac`)
	if err := updateTool("demo"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.calls(), "--pull --no-cache") {
		t.Error("an update must install the tool as a new user gets it today")
	}
	var rev review
	if err := readJSON(pendingPath("demo"), &rev); err != nil {
		t.Fatal(err)
	}
	if len(rev.Changes) != 1 || !strings.Contains(rev.Changes[0], "yt-dlp 1 -> 2") || strings.Contains(rev.Changes[0], "python") {
		t.Errorf("changes: %q", rev.Changes)
	}
	if got := rev.Results[0].Parts["yt-dlp"]; got != "2" {
		t.Errorf("noted yt-dlp %q", got)
	}
}

func TestUnreadablePartsStopTheSeries(t *testing.T) {
	f := project(t)
	f.write("tools/demo/recipe.json", strings.Replace(f.reads("tools/demo/recipe.json"), `"sites"`, `"parts": ["versions"], "sites"`, 1))
	f.runs(`case "$*" in *versions) exit 1 ;; *) echo teapot coffee hello ;; esac`)
	if err := updateTool("demo"); err == nil || !strings.Contains(err.Error(), "old results kept") {
		t.Errorf("got %v", err)
	}
}

func TestCauseKnowsParts(t *testing.T) {
	was, now := map[string]string{"yt-dlp": "1"}, map[string]string{"yt-dlp": "2", "deno": "3"}
	if got := moved(was, now); got != "deno none -> 3, yt-dlp 1 -> 2" {
		t.Errorf("moved: %q", got)
	}
	if moved(now, now) != "" || moved(nil, nil) != "" || moved(nil, now) == "" {
		t.Error("same parts must say nothing, and unknown ones must say so")
	}
	if got := cause("v1", "v2", "works", "blocked", "works", moved(was, now)); !strings.Contains(got, "or one of its parts") {
		t.Errorf("a new version is not the only suspect: %s", got)
	}
}

// Too many browsers at once starve the VM, and the scraper takes the blame.
func TestSeriesLeavesRoom(t *testing.T) {
	f := project(t)
	rec := recipe{Version: "v1.0", Sites: map[string]map[string][]string{}}
	var known, keys []string
	for i := range 10 {
		id := fmt.Sprintf("s%d", i)
		known, keys = append(known, fmt.Sprintf(`"%s": {"checks": {"page": ["hello"]}}`, id)), append(keys, id)
		rec.Sites[id] = map[string][]string{"page": {"demo"}}
	}
	f.write("sites.json", "{"+strings.Join(known, ",")+"}")
	f.runs(`echo + >> "$HOME/running"; sleep 0.1; echo - >> "$HOME/running"; echo hello`)
	if rs, err := series("demo", rec, keys, 2, false); err != nil || len(rs) != len(keys) {
		t.Fatalf("%d results, %v", len(rs), err)
	}
	now, most := 0, 0
	for _, c := range f.reads(filepath.Join(f.home, "running")) {
		switch c {
		case '+':
			now++
		case '-':
			now--
		}
		most = max(most, now)
	}
	if most > atOnce || most < 2 {
		t.Errorf("%d containers at once, want up to %d", most, atOnce)
	}
}
