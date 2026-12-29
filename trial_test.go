package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestPublicLink(t *testing.T) {
	for in, want := range map[string]string{
		"example.com/a?b=1&c=2": "https://example.com/a?b=1&c=2",
		"http://example.com":    "http://example.com",
		"file:///etc/passwd.d":  "", "localhost:3000": "", "http://192.168.1.1/": "", "http://127.0.0.1/": "",
		"http://169.254.169.254/": "", "https://me:secret@example.com": "", "": "",
	} {
		if got, _ := publicLink(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestSiteOf(t *testing.T) {
	for link, want := range map[string]string{
		"https://youtu.be/abc": "youtube", "https://old.reddit.com/r/x": "reddit", "https://www.amazon.co.uk/dp/1": "amazon",
		"https://netflix.com/": "", "https://notgithub.com/": "", "https://amazon.com.evil.org/": "",
	} {
		if got := siteOf(link); got != want {
			t.Errorf("%s: got %q, want %q", link, got, want)
		}
	}
}

// Every recipe must be able to take someone else's link, or a topic.
func TestAim(t *testing.T) {
	recipes, _ := filepath.Glob("tools/*/recipe.json")
	for _, path := range recipes {
		var rec recipe
		if err := readJSON(path, &rec); err != nil {
			t.Fatal(err)
		}
		inputs := map[string]string{"https://example.com/?q=$(id)": "", "https://github.com/golang/go/issues/1": ""}
		if searches(rec) {
			inputs = map[string]string{"rust; id": "github"}
			if _, _, _, err := aim(rec, "rust", ""); err == nil {
				t.Errorf("%s: a search needs a site", path)
			}
		}
		for input, site := range inputs {
			_, cmds, known, err := aim(rec, input, site)
			if err != nil || len(cmds) == 0 || known != searches(rec) {
				t.Errorf("%s, %s: %v %v %v", path, input, cmds, known, err)
			}
			for _, cmd := range cmds {
				n := 0
				for _, arg := range cmd {
					if arg == input { // whole argument, so a shell never reads it
						n++
					}
				}
				if n != 1 {
					t.Errorf("%s: the input must be one argument of %q", path, cmd)
				}
			}
		}
		for id, all := range rec.Sites {
			for check, cmd := range all {
				if link := linkOf(cmd); link != "" {
					if got, cmds, known, _ := aim(rec, link, ""); got != id || !known || cmds[check] == nil {
						t.Errorf("%s: our own page on %s must be judged", path, id)
					}
				}
			}
		}
	}
}

func TestPrintable(t *testing.T) {
	if got := printable("a\x1b]0;title\x07b\n\u009bc \x1b[95mred\x1b[0m"); got != "a]0;titleb\nc red" {
		t.Errorf("got %q", got)
	}
}

func TestServeRefusesOtherSites(t *testing.T) {
	ran := 0
	var wg sync.WaitGroup
	h := handler(context.Background(), &wg, func(_ context.Context, tool, input, _ string, step func(string)) (trial, error) {
		ran++
		step("running")
		return trial{Tool: tool, Text: "<b>" + input, attempt: attempt{Outcome: "pass"}}, nil
	})
	post := func(host, origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://"+host+"/try", strings.NewReader(`{"tool":"curl","input":"https://example.com"}`))
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, from := range [][2]string{{address, "https://evil.example"}, {address, ""}, {address, "null"}, {"evil.example:4173", "http://evil.example:4173"}} {
		if w := post(from[0], from[1]); w.Code != http.StatusForbidden {
			t.Errorf("%v: got %d", from, w.Code)
		}
	}
	if ran != 0 {
		t.Fatal("a refused request must not run anything")
	}
	w := post(address, "http://"+address)
	if lines := strings.Split(strings.TrimSpace(w.Body.String()), "\n"); w.Code != 200 || len(lines) != 2 || !strings.Contains(lines[0], `"step":"running"`) || !strings.Contains(lines[1], `"trial"`) {
		t.Errorf("our own page: %d %s", w.Code, w.Body)
	}
}
