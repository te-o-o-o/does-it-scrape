package main

import "testing"

func TestMissingFacts(t *testing.T) {
	out := `{"text":"We\u2019re no\nstrangers   to love"}`
	if m := missingFacts(out, []string{"We're no strangers to love"}); len(m) != 0 {
		t.Errorf("formatting must not matter, missing %v", m)
	}
	if m := missingFacts(`H\u01af\u1edaNG D\u1eaaN \ud83d\udc49 go`, []string{"HƯỚNG DẪN 👉 go"}); len(m) != 0 {
		t.Errorf("JSON escapes must not matter, missing %v", m)
	}
	if m := missingFacts("Scout, Suki &amp; Stella", []string{"Scout, Suki & Stella"}); len(m) != 0 {
		t.Errorf("HTML entities must not matter, missing %v", m)
	}
	if m := missingFacts("Just a moment... verify you are human", []string{"strangers to love"}); len(m) != 1 {
		t.Error("a captcha page must not pass")
	}
}

func TestVerdict(t *testing.T) {
	p, x := attempt{Outcome: "pass"}, attempt{Outcome: "error"}
	for want, as := range map[string][]attempt{"works": {p, p}, "unreliable": {p, x}, "broken": {x, x}} {
		if got := verdict(as, false, false); got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
	if got := verdict([]attempt{x, x}, true, false); got != "needs-login" {
		t.Errorf("documented login: got %s", got)
	}
	if got := verdict([]attempt{p, x}, true, false); got != "unreliable" {
		t.Errorf("partly works without login: got %s", got)
	}
	if got := verdict([]attempt{x, x}, false, true); got != "blocked" {
		t.Errorf("site never promised: got %s", got)
	}
	turned := attempt{Outcome: "missing", Wall: wall("Prove your humanity")}
	if got := verdict([]attempt{turned, turned}, false, false); got != "blocked" {
		t.Errorf("refused by the site each time: got %s", got)
	}
	if got := verdict([]attempt{turned, x}, false, false); got != "broken" {
		t.Errorf("failed once for another reason: got %s", got)
	}
	if got := verdict([]attempt{{Outcome: "partial"}, x}, false, true); got != "incomplete" {
		t.Errorf("some facts found: got %s", got)
	}
}
