package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStrongest(t *testing.T) {
	tool := func(name, cmd string, seconds float64, verdicts map[string]string) pageTool {
		p := pageTool{Name: name, Commands: map[string][]string{}, Results: map[string]result{}}
		for id, v := range verdicts {
			p.Commands[id] = []string{cmd}
			p.Results[id] = result{Verdict: v, Attempts: []attempt{{Seconds: seconds}}}
		}
		return p
	}
	tools := []pageTool{
		tool("weak", "weak https://a.b", 1, map[string]string{"x": "blocked", "github": "works"}),
		tool("slow", "slow https://a.b", 9, map[string]string{"x": "works", "github": "works"}),
		tool("fast", "fast https://a.b", 2, map[string]string{"x": "works", "github": "works", "reddit": "blocked"}),
		tool("topic", "topic 'Claude Code'", 1, map[string]string{"x": "works", "github": "works", "reddit": "works"}),
		tool("reader", "reader https://a.b", 1, map[string]string{"reddit": "works"}),
	}
	for site, want := range map[string][]string{
		"":       {"fast", "slow", "reader", "weak"},
		"reddit": {"reader", "slow", "weak", "fast"},
	} {
		if got := strongest(tools, site); !slices.Equal(got, want) {
			t.Errorf("%q: got %v, want %v", site, got, want)
		}
	}
}

func TestChain(t *testing.T) {
	answers := map[string]trial{
		"crash":   {attempt: attempt{Outcome: "error"}},
		"captcha": {Text: "prove it", attempt: attempt{Outcome: "pass", Wall: "A captcha."}},
		"empty":   {Text: " \n", attempt: attempt{Outcome: "pass"}},
		"partial": {Text: "x", Judged: true, attempt: attempt{Outcome: "partial"}},
		"good":    {Tool: "good", Text: "data", Judged: true, attempt: attempt{Outcome: "pass"}},
	}
	run := func(_ context.Context, tool, _, _ string, _ func(string)) (trial, error) {
		switch tool {
		case "install":
			return trial{}, fmt.Errorf("%w: exit 1", errInstall)
		case "sandbox":
			return trial{}, errors.New("no sandbox")
		}
		return answers[tool], nil
	}
	var failed []string
	try := func(tools ...string) (trial, []string, error) {
		failed = nil
		return chain(context.Background(), run, tools, "https://a.b", func(string, string) {}, func(tool, _ string) { failed = append(failed, tool) })
	}
	got, left, err := try("crash", "captcha", "empty", "partial", "install", "good", "spare")
	if err != nil || got.Tool != "good" || !slices.Equal(left, []string{"spare"}) || len(failed) != 5 {
		t.Errorf("got %v, left %v, failed %v, %v", got, left, failed, err)
	}
	if _, _, err := try("crash", "empty"); !errors.Is(err, errNoneLeft) || len(failed) != 2 {
		t.Errorf("none works: %v, %v", failed, err)
	}
	// An answer that does not match the address is kept, in case nobody does better.
	answers["doubt"] = trial{Tool: "doubt", Text: strings.Repeat("some other page ", 9), Unsure: true, attempt: attempt{Outcome: "pass"}}
	send := func(link string, tools ...string) string {
		got, _, err := chain(context.Background(), run, tools, link, func(string, string) {}, func(string, string) {})
		if err != nil {
			t.Error(err)
		}
		return got.Tool
	}
	if got := send("https://a.b/dishwasher", "doubt", "good"); got != "good" {
		t.Errorf("a proven answer must win, got %s", got)
	}
	if got := send("https://a.b/dishwasher", "crash", "doubt", "empty"); got != "doubt" {
		t.Errorf("nobody does better, got %s", got)
	}
	if got := send("https://a.b/", "doubt", "good"); got != "doubt" {
		t.Errorf("nothing to compare with, so the first answer is enough, got %s", got)
	}
	stopped, stop := context.WithCancel(context.Background())
	stop()
	if _, _, err := chain(stopped, run, []string{"install", "good"}, "https://a.b", func(string, string) {}, func(string, string) {}); err == nil {
		t.Error("a stop during an install must not start the next one")
	}
	if _, _, err := try("sandbox", "good"); err == nil || errors.Is(err, errNoneLeft) || len(failed) != 0 {
		t.Errorf("no sandbox must stop the chain: %v, %v", failed, err)
	}
}

// What the page announces must be what the server then does.
func TestAllOrders(t *testing.T) {
	data, err := loadPage()
	if err != nil {
		t.Fatal(err)
	}
	all := allOrders(data.Tools)
	for site, link := range map[string]string{"": "https://example.com", "reddit": "https://www.reddit.com/r/golang", "x": "https://x.com/jack"} {
		got, err := line(link, nil)
		if err != nil || len(got) == 0 || !slices.Equal(got, all[site]) {
			t.Errorf("%q: the page says %v, the chain does %v (%v)", site, all[site], got, err)
		}
	}
}
