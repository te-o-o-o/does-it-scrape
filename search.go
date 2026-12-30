package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"time"
)

// Some tools search instead of reading a given page, so there is no fact to
// expect in advance. A search passes when one of its results really exists:
// we ask the site itself for the title behind a returned link, and that title
// must be in the tool's output.
const searchCheck = "search"

type lookup struct {
	url   *regexp.Regexp
	title func(link string) (string, error)
}

// Without an account no tool has given us a link on these: until one does,
// a result there cannot be confirmed, and nothing is saved.
var noLookup = func(link string) (string, error) { return "", errors.New("we don't know how to confirm " + link) }

var searchable = map[string]lookup{
	"x":         {regexp.MustCompile(`https://(?:x|twitter)\.com/\w+/status/\d+`), noLookup},
	"instagram": {regexp.MustCompile(`https://www\.instagram\.com/(?:p|reel)/[\w-]+`), noLookup},
	"linkedin":  {regexp.MustCompile(`https://(?:www|[a-z]{2})\.linkedin\.com/(?:posts|pulse|jobs/view)/[\w%-]+`), noLookup},
	"amazon":    {regexp.MustCompile(`https://www\.amazon\.com/(?:[\w-]+/)?dp/\w{10}`), noLookup},
	"youtube": {regexp.MustCompile(`https://www\.youtube\.com/watch\?v=[\w-]{11}`), func(link string) (string, error) {
		var r struct{ Title string }
		err := getJSON("https://www.youtube.com/oembed?format=json&url="+url.QueryEscape(link), &r)
		return r.Title, err
	}},
	"github": {regexp.MustCompile(`https://github\.com/[\w.-]+/[\w.-]+/(?:issues|pull)/\d+`), func(link string) (string, error) {
		// The page and not the API: 60 anonymous API calls an hour ran out in one series.
		b, err := get(link)
		if err != nil {
			return "", err
		}
		t := regexp.MustCompile(`<title>(.*?)(?: by \S+)? · (?:Issue|Pull Request) #`).FindSubmatch(b)
		if t == nil {
			return "", errors.New("no title on " + link)
		}
		return html.UnescapeString(string(t[1])), nil
	}},
	"tiktok": {regexp.MustCompile(`https://www\.tiktok\.com/@[\w.-]+/video/\d+`), func(link string) (string, error) {
		b, err := get(link) // TikTok's oEmbed no longer gives the title
		if err != nil {
			return "", err
		}
		d := regexp.MustCompile(`"desc":"((?:[^"\\]|\\.)+)"`).FindSubmatch(b)
		if d == nil {
			return "", errors.New("no description on " + link)
		}
		var s string
		if err := json.Unmarshal([]byte(`"`+string(d[1])+`"`), &s); err != nil {
			return "", err
		}
		r := []rune(s) // tools shorten long captions
		return string(r[:min(len(r), 40)]), nil
	}},
	"reddit": {regexp.MustCompile(`https://(?:www\.)?reddit\.com/r/\w+/comments/\w+`), func(link string) (string, error) {
		var r struct{ HTML string }
		if err := getJSON("https://www.reddit.com/oembed?url="+url.QueryEscape(link+"/"), &r); err != nil {
			return "", err
		}
		if t := regexp.MustCompile(`<a [^>]*>([^<]+)</a>`).FindStringSubmatch(r.HTML); t != nil {
			return html.UnescapeString(t[1]), nil
		}
		return "", nil
	}},
}

// confirmed returns an error when the site could not be asked: that says nothing
// about the tool and must never count against it.
func confirmed(out, site string) (bool, error) {
	l, tried := searchable[site], map[string]bool{}
	var failed error
	asked := false
	for _, link := range l.url.FindAllString(out, -1) {
		if tried[link] {
			continue
		}
		if len(tried) == 3 {
			break
		}
		tried[link] = true
		title, err := l.title(link)
		if err != nil {
			failed = err
			continue
		}
		asked = true
		if title != "" && len(missingFacts(out, []string{title})) == 0 {
			return true, nil
		}
	}
	if asked {
		failed = nil
	}
	return false, failed
}

func getJSON(u string, v any) error {
	b, err := get(u)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func get(u string) ([]byte, error) {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "does-it-scrape")
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", u, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 5<<20))
}
