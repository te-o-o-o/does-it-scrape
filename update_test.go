package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestVersion(t *testing.T) {
	for tag, want := range map[string]string{"curl-8_24_0": "8.24.0", "v0.9.7": "v0.9.7", "../../x": "", "nightly": ""} {
		if got, _ := version("curl", tag); got != want {
			t.Errorf("%s: got %q, want %q", tag, got, want)
		}
	}
}

func TestStale(t *testing.T) {
	now := time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC)
	fresh, old := result{Date: "2026-12-23T00:00:00Z"}, result{Date: "2026-12-21T00:00:00Z"}
	if stale(map[string]result{"a": fresh}, now) {
		t.Error("6 days is not stale")
	}
	if !stale(map[string]result{"a": fresh, "b": old}, now) {
		t.Error("one site older than a week makes the tool stale")
	}
}

func TestCause(t *testing.T) {
	for again, want := range map[string]string{"": "unknown", "blocked": "the site", "works": "new version", "unreliable": "unclear"} {
		if got := cause("v1", "v2", "works", "blocked", again, ""); !strings.Contains(got, want) {
			t.Errorf("old version gets %q: %s", again, got)
		}
	}
}

// publish edits the README as text, so every version must be there exactly once.
func TestReadmeVersions(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	recipes, _ := filepath.Glob("tools/*/recipe.json")
	for _, path := range recipes {
		var rec recipe
		if err := readJSON(path, &rec); err != nil {
			t.Fatal(err)
		}
		name := "**" + filepath.Base(filepath.Dir(path)) + "** " + rec.Version + " "
		if n := strings.Count(string(readme), name); n != 1 {
			t.Errorf("README.md has %q %d times, want once", name, n)
		}
	}
}
