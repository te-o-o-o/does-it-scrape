package main

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
)

// errInstall is about one scraper: a chain goes on with the next one.
var errInstall = errors.New("install failed, nothing was tested")

var errNoneLeft = errors.New("no scraper got this page")

// strongest orders the scrapers that take a link by our own results: first those
// that work on this very site, then by how many sites they work on. The faster
// one breaks a tie.
func strongest(tools []pageTool, site string) []string {
	type rank struct {
		name        string
		here, works int
		seconds     float64
	}
	var ranks []rank
	for _, t := range tools {
		r := rank{name: t.Name, here: 1} // not tested here: better than a known failure
		takesLinks := false
		for id, res := range t.Results {
			takesLinks = takesLinks || slices.ContainsFunc(t.Commands[id], func(c string) bool { return strings.Contains(c, "://") })
			if res.Verdict == "works" {
				r.works++
				r.seconds += median(res.Attempts)
			}
			if id == site {
				r.here = map[string]int{"works": 3, "unreliable": 2}[res.Verdict]
			}
		}
		if takesLinks {
			ranks = append(ranks, r)
		}
	}
	slices.SortFunc(ranks, func(a, b rank) int {
		return cmp.Or(b.here-a.here, b.works-a.works, cmp.Compare(a.seconds, b.seconds), strings.Compare(a.name, b.name))
	})
	names := make([]string, len(ranks))
	for i, r := range ranks {
		names[i] = r.name
	}
	return names
}

// orders is site -> the scrapers a chain tries there; "" is any site not listed.
type orders map[string][]string

func allOrders(tools []pageTool) orders {
	all := orders{"": strongest(tools, "")}
	for id := range hosts { // the sites line recognises from a link
		all[id] = strongest(tools, id)
	}
	return all
}

func median(as []attempt) float64 {
	s := make([]float64, len(as))
	for i, a := range as {
		s[i] = a.Seconds
	}
	slices.Sort(s)
	return s[len(s)/2]
}

// line finds the scrapers to try on a link, without those already tried.
func line(input string, tried []string) ([]string, error) {
	link, err := publicLink(input)
	if err != nil {
		return nil, err
	}
	data, err := loadPage()
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(strongest(data.Tools, siteOf(link)), func(t string) bool { return slices.Contains(tried, t) }), nil
}

const unproven = "Nothing shows that it is the right page."

// chain sends one scraper after the other and stops at the first that gets the
// page. left are those it did not need. When an answer does not match the
// address it goes on, and comes back to the first of those if nobody does better.
func chain(ctx context.Context, run runner, tools []string, link string, step, failed func(tool, s string)) (t trial, left []string, err error) {
	var spare *trial
	for i, tool := range tools {
		t, err := run(ctx, tool, link, "", func(s string) { step(tool, s) })
		if err != nil && (ctx.Err() != nil || !errors.Is(err, errInstall)) {
			return t, nil, err // stopped, or a problem every scraper would meet
		}
		why := errInstall.Error()
		if err == nil {
			why = t.problem()
		}
		if why == "" && t.Unsure && len(subject(link)) > 0 { // without words in the address, nobody could do better
			why, spare = unproven, cmp.Or(spare, &t)
		}
		if why == "" {
			return t, tools[i+1:], nil
		}
		failed(tool, why)
	}
	if spare != nil {
		return *spare, nil, nil
	}
	return trial{}, nil, errNoneLeft
}

// problem says why a chain should go on, or "". On a page we don't know, a long
// refusal we have never met still looks like a success.
func (t trial) problem() string {
	switch {
	case t.Wall != "":
		return t.Wall
	case t.Outcome == "error" || t.Outcome == "timeout" || t.Judged && t.Outcome != "pass":
		return t.says()
	case strings.TrimSpace(t.Text) == "":
		return "Nothing came back."
	case !t.Judged:
		return hidden(t.Text)
	}
	return ""
}
