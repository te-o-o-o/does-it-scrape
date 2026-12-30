package main

import (
	"encoding/json"
	"html"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// noise is what surrounds the text of a page: code, images and addresses.
var noise = regexp.MustCompile(`(?is)<script\b.*?</script>|<style\b.*?</style>|<[^>]*>` +
	`|!\[[^\]]*\]\([^)]*\)|\]\([^)]*\)|https?://\S+`)

// visible is what a person would read. agent-reach wraps the page in JSON, and
// its own keys must not count as text.
func visible(out string) string {
	var wrapped struct {
		Items []struct{ Title, Text string }
	}
	if json.Unmarshal([]byte(out), &wrapped) == nil && len(wrapped.Items) > 0 {
		out = ""
		for _, item := range wrapped.Items {
			out += item.Title + "\n" + item.Text + "\n"
		}
	}
	return noise.ReplaceAllString(html.UnescapeString(out), " ")
}

// readable counts the letters and digits a person would read in an output.
func readable(text string) int {
	n := 0
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			n++
		}
	}
	return n
}

// An article can hold these words too, so they only count in a short answer.
var refusal = regexp.MustCompile(`(?i)access (to this page has been )?denied|pardon our interruption|you have been blocked|request unsuccessful` +
	`|(verify|confirm|checking)( that| if)? you are (a )?human|are you a robot|checking your browser|unusual traffic|robot or human|humans only|client challenge|enable (js|javascript|cookies)|javascript is disabled`)

// Measured on 2026-12-30 on our own logs and a few tiny pages: refusals without
// a word of explanation had 47 readable characters at most, real pages 72 or more.
const (
	fewest  = 60
	short   = 1000
	smallKB = 50 // a bigger page can keep its data in its code, like TikTok's
)

// hidden finds the refusals wall does not know, on a page nobody checked. It is
// a guess: it can make a chain go on, never a published verdict.
func hidden(out string) string {
	text := visible(out)
	n := readable(text)
	switch {
	case n < short && refusal.MatchString(text):
		return "The site answered with a short refusal instead of the page."
	case n < fewest && len(out) < smallKB<<10:
		return "Almost no text came back: the site probably refused without saying so."
	}
	return ""
}

var accents = strings.NewReplacer("à", "a", "â", "a", "ä", "a", "á", "a", "ã", "a", "å", "a", "ç", "c", "é", "e", "è", "e", "ê", "e", "ë", "e", "í", "i", "î", "i", "ï", "i",
	"ñ", "n", "ó", "o", "ô", "o", "ö", "o", "õ", "o", "ú", "u", "ù", "u", "û", "u", "ü", "u", "œ", "oe")

// plain drops capitals and accents: addresses rarely have them, pages do.
func plain(s string) string { return accents.Replace(strings.ToLower(s)) }

// Words an address holds on any site: they prove nothing.
var common = strings.Fields("html index site searchpage page pages item items search product products browse category questions reviews article articles section http https")

// subject lists the words of an address that tell what its page is about.
func subject(link string) []string {
	u, err := url.Parse(link)
	if err != nil {
		return nil
	}
	path := u.Path
	for _, values := range u.Query() {
		path += " " + strings.Join(values, " ")
	}
	words := strings.FieldsFunc(plain(path), func(r rune) bool { return !unicode.IsLetter(r) })
	return slices.DeleteFunc(words, func(w string) bool { return len(w) < 4 || slices.Contains(common, w) })
}

// mentions tells whether an output holds at least half of those words. Its own
// addresses are left out: a refusal often repeats the one it refused.
func mentions(out, link string) bool {
	words, text, found := subject(link), plain(visible(out)), 0
	for _, w := range words {
		if strings.Contains(text, w) {
			found++
		}
	}
	return found > 0 && found*2 >= len(words)
}
