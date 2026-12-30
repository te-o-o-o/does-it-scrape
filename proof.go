package main

import (
	"errors"
	"html"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

var errNoProof = errors.New("nothing to expect from this link")

var (
	tags       = regexp.MustCompile(`<[^>]*>`)
	addresses  = regexp.MustCompile(`\]\([^)]*\)|https?:(?:\\?/){2}[^\s"'<>)]+|pic\.twitter\.com/\w+`)
	tweet      = regexp.MustCompile(`(?s)<p[^>]*>(.*?)</p>`)
	repository = regexp.MustCompile(`^https://(?:www\.)?github\.com/[\w.-]+/[\w.-]+/?$`)
	repoTitle  = regexp.MustCompile(`<title>GitHub - [\w.-]+/[\w.-]+: (.*?) · GitHub</title>`)
	caption    = regexp.MustCompile(`(?s)property="og:description" content="[^"]*? - (\S+) on [^":]*: &quot;(.*?)&quot;`)
	company    = regexp.MustCompile(`(?s)property="og:description" content="[^"]*? followers on LinkedIn\. ([^"|]*)`)
	jobSearch  = regexp.MustCompile(`linkedin\.com/jobs/(?:search|[\w%-]+-jobs)`)
	jobLink    = regexp.MustCompile(`linkedin\.com/jobs/view/[^\s)"?]*?(\d{6,})`)
	productID  = regexp.MustCompile(`/(?:dp|gp/product)/(\w{10})(?:[/?]|$)`)
)

// proofs asks each site we present what the page behind a link must hold. The
// answer comes from the site and never from a scraper.
var proofs = map[string]func(link string) ([]string, error){
	"youtube": func(link string) ([]string, error) {
		facts, err := embedded("https://www.youtube.com/oembed?format=json&url=", link)
		return facts[:1], err // the author can be “LuisFonsiVEVO” where the page says “Luis Fonsi”
	},
	"reddit": func(link string) ([]string, error) { return embedded("https://www.reddit.com/oembed?url=", link) },
	"x": func(link string) ([]string, error) {
		var r struct {
			HTML   string
			Author string `json:"author_name"`
		}
		if err := getJSON("https://publish.twitter.com/oembed?omit_script=1&url="+url.QueryEscape(link), &r); err != nil {
			return nil, err
		}
		text := tweet.FindStringSubmatch(r.HTML)
		if text == nil {
			return nil, errNoProof
		}
		return []string{html.UnescapeString(tags.ReplaceAllString(text[1], " ")), r.Author}, nil
	},
	"tiktok": func(link string) ([]string, error) { return titled("tiktok", link) },
	"github": func(link string) ([]string, error) {
		if !repository.MatchString(link) {
			return titled("github", link)
		}
		b, err := get(link)
		if err != nil {
			return nil, err
		}
		about := repoTitle.FindSubmatch(b)
		if about == nil {
			return nil, errNoProof
		}
		return []string{html.UnescapeString(string(about[1]))}, nil
	},
	"instagram": func(link string) ([]string, error) {
		b, err := get(link)
		if err != nil {
			return nil, err
		}
		post := caption.FindSubmatch(b)
		if post == nil {
			return nil, errNoProof
		}
		return []string{html.UnescapeString(string(post[2])), html.UnescapeString(string(post[1]))}, nil
	},
	"linkedin": func(link string) ([]string, error) {
		b, err := get(link)
		if err != nil {
			return nil, err
		}
		about := company.FindSubmatch(b)
		if about == nil {
			return nil, errNoProof
		}
		return []string{html.UnescapeString(string(about[1]))}, nil
	},
	// Amazon answers nobody, but a product page shows its own number.
	"amazon": func(link string) ([]string, error) {
		id := productID.FindStringSubmatch(link)
		if id == nil {
			return nil, errNoProof
		}
		return []string{id[1]}, nil
	},
}

func embedded(api, link string) ([]string, error) {
	var r struct {
		Title  string
		Author string `json:"author_name"`
	}
	err := getJSON(api+url.QueryEscape(link), &r)
	return []string{r.Title, r.Author}, err
}

// titled reuses what confirms a search result.
func titled(site, link string) ([]string, error) {
	if searchable[site].url.FindString(link) == "" {
		return nil, errNoProof
	}
	title, err := searchable[site].title(link)
	return []string{title}, err
}

// letters keeps what no scraper changes: links, emojis, punctuation and markdown
// all vary from one to the other.
func letters(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, norm(addresses.ReplaceAllString(s, " ")))
}

// proven tells whether an output holds what the site says about this page. It is
// false too when the site told us nothing we can use.
func proven(site, link, out string) bool {
	if jobSearch.MatchString(link) {
		return listsJobs(link, out)
	}
	facts, err := proofs[site](link)
	if err != nil || len([]rune(letters(facts[0]))) < 8 { // “Hi” is on every page
		return false
	}
	out = letters(out)
	for _, fact := range facts {
		f := []rune(letters(fact))
		if !strings.Contains(out, string(f[:min(len(f), 40)])) { // tools shorten long titles
			return false
		}
	}
	return true
}

// listsJobs is for a LinkedIn search, whose results change all day: it must hold
// several job offers, with their links, and the words searched for.
func listsJobs(link, out string) bool {
	offers := map[string]bool{}
	for _, m := range jobLink.FindAllStringSubmatch(out, -1) {
		offers[m[1]] = true
	}
	u, err := url.Parse(link)
	if err != nil || len(offers) < 3 {
		return false
	}
	text := plain(visible(out))
	for _, word := range strings.Fields(plain(u.Query().Get("keywords"))) {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}
