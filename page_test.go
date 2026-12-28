package main

import (
	"bytes"
	"slices"
	"testing"
)

func TestFill(t *testing.T) {
	data := pageData{Tools: []pageTool{{Name: "</script><script>alert(1)"}}}
	out, err := fill([]byte("<script>const DATA = "+dataSlot+";</script>"), data)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(out, []byte("</script>")) != 1 {
		t.Errorf("a value must not close the script: %s", out)
	}
	if _, err := fill([]byte("no slot"), data); err == nil {
		t.Error("a template without a data slot must be refused")
	}
}

// Every published result must be known to the page, with a verdict it can draw.
func TestLoadPage(t *testing.T) {
	data, err := loadPage()
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{"works": true, "unreliable": true, "needs-login": true, "blocked": true, "broken": true}
	for _, tool := range data.Tools {
		for id, r := range tool.Results {
			if tool.How[id] == "" && tool.How["*"] == "" {
				t.Errorf("%s on %s: the card does not say how it gets the page", tool.Name, id)
			}
			if r.Verdict != "works" && !slices.ContainsFunc(r.Attempts, func(a attempt) bool { return a.Wall != "" }) {
				t.Errorf("%s on %s: read the logs and name what stood in the way in wall.go", tool.Name, id)
			}
			if !known[r.Verdict] || len(r.Attempts) < minAttempts || r.Site != id || r.Tool != tool.Name {
				t.Errorf("%s on %s: unusable result %+v", tool.Name, id, r)
			}
		}
	}
}
