package main

import (
	"html"
	"regexp"
	"unicode"
)

// noise is what surrounds the text of a page: the scraper's own lines, code,
// images and addresses.
var noise = regexp.MustCompile(`(?is)={20,}[^=]*Crawl4AI Cloud.*?={20,}` +
	`|(?-s:\[[\d :-]{19}\] [A-Z]+: .*)` +
	`|<script\b.*?</script>|<style\b.*?</style>|<[^>]*>` +
	`|!\[[^\]]*\]\([^)]*\)|\]\([^)]*\)|https?://\S+`)

// readable counts the letters and digits a person would read in an output.
func readable(out string) int {
	n := 0
	for _, r := range noise.ReplaceAllString(html.UnescapeString(out), " ") {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			n++
		}
	}
	return n
}

// An article can hold these words too, so they only count in a short answer.
var refusal = regexp.MustCompile(`(?i)access (to this page has been )?denied|pardon our interruption|you have been blocked|request unsuccessful` +
	`|(verify|confirm|checking)( that| if)? you are (a )?human|are you a robot|checking your browser|unusual traffic|enable javascript and cookies`)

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
	n := readable(out)
	switch {
	case n < short && refusal.MatchString(out):
		return "The site answered with a short refusal instead of the page."
	case n < fewest && len(out) < smallKB<<10:
		return "Almost no text came back: the site probably refused without saying so."
	}
	return ""
}
