package main

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// sites that answer the same thing to everyone, instead of the real ones.
func says(t *testing.T, site string, err error, facts ...string) {
	was := proofs[site]
	t.Cleanup(func() { proofs[site] = was })
	proofs[site] = func(string) ([]string, error) { return facts, err }
}

func TestProven(t *testing.T) {
	const post = "https://www.reddit.com/r/IAmA/comments/z1c9z/i_am_barack_obama_president/"
	says(t, "reddit", nil, "I am Barack Obama, President of the US -- AMA 🎉", "President_Obama")
	for name, c := range map[string]struct {
		out  string
		want bool
	}{
		"plain":                    {"I am Barack Obama, President of the US -- AMA by President_Obama", true},
		"markdown":                 {"# I am **Barack Obama**, President of [the US](https://a.b/c) \\-\\- AMA\nu/President\\_Obama", true},
		"JSON":                     {`{"title": "I am Barack Obama, President of the US -- AMA \ud83c\udf89", "author": "President_Obama"}`, true},
		"another post":             {"I am someone else, ask me anything. By President_Obama", false},
		"the title alone":          {"I am Barack Obama, President of the US -- AMA", false},
		"it repeats the address":   {"Blocked: " + post + " President_Obama", false},
		"address escaped, in JSON": {`{"url":"https:\/\/www.reddit.com\/r\/IAmA\/i_am_barack_obama_president_of_the_us_ama\/","by":"President_Obama"}`, false},
	} {
		if got := proven("reddit", post, c.out); got != c.want {
			t.Errorf("%s: got %v", name, got)
		}
	}
	says(t, "x", nil, "Hi", "jack")
	if proven("x", "https://x.com/jack/status/1", "Hi jack") {
		t.Error("a text this short is on any page")
	}
	says(t, "x", errors.New("no answer"))
	if proven("x", "https://x.com/jack/status/1", "Hi jack") {
		t.Error("a site that does not answer proves nothing")
	}
}

func TestAmazonNumber(t *testing.T) {
	const link = "https://www.amazon.com/Pragmatic-Programmer/dp/0135957052/ref=x"
	if !proven("amazon", link, "Hardcover, 352 pages\nISBN-10 : 0135957052") {
		t.Error("the page shows its number")
	}
	if proven("amazon", link, "Sorry, something went wrong with "+link) {
		t.Error("the number in an address proves nothing")
	}
	if proven("amazon", "https://www.amazon.com/s?k=dishwasher", "dishwasher") {
		t.Error("a search page has no number")
	}
}

func TestSiteHasTheLastWord(t *testing.T) {
	f := project(t)
	says(t, "x", nil, "Just a moment... is what Cloudflare says", "Ada")
	send := func(text string) trial {
		t.Helper()
		f.runs("echo '" + text + "'")
		got, err := runTrial(context.Background(), "demo", "https://x.com/ada/status/12", "", func(string) {})
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := send("Ada: Just a moment... is what Cloudflare says"); got.problem() != "" || got.Unsure || !got.Judged {
		t.Errorf("a page about a refusal is not a refusal: %+v", got)
	}
	if got := send("A status by ada, but one that is not at all the one asked for, so it proves nothing"); got.problem() != "" || !got.Unsure {
		t.Errorf("another page of the site: %+v", got)
	}
	says(t, "x", errNoProof)
	if got := send("Menu, search, profile, more. Ada has many a status here, but the site did not tell us which"); !got.Unsure {
		t.Errorf("without a word from the site, the words of the address are not enough: %+v", got)
	}
	if got := send("Just a moment..."); got.problem() == "" {
		t.Errorf("a real refusal: %+v", got)
	}
}

func TestJobSearch(t *testing.T) {
	const search = "https://www.linkedin.com/jobs/search-results/?keywords=php+symfony&geoId=1"
	offer := func(id string) string {
		return "[Developer](https://fr.linkedin.com/jobs/view/developer-at-acme-" + id + "?trk=x)\n"
	}
	three := offer("4500000001") + offer("4500000002") + offer("4500000003")
	for name, c := range map[string]struct {
		out  string
		want bool
	}{
		"offers":            {"PHP and Symfony jobs\n" + three, true},
		"same offer thrice": {"PHP and Symfony jobs\n" + strings.Repeat(offer("4500000001"), 3), false},
		"another search":    {"Java jobs\n" + three, false},
		"sign-in page":      {"Sign in to see PHP and Symfony jobs", false},
	} {
		if got := proven("linkedin", search, c.out); got != c.want {
			t.Errorf("%s: got %v", name, got)
		}
	}
}
