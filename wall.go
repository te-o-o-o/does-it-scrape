package main

import "regexp"

// walls are the refusals we have met. What a result says about a failure comes
// from this list, never from the raw output: that holds the site's content.
var walls = []struct {
	sign *regexp.Regexp
	says string
}{
	{regexp.MustCompile(`Prove your humanity`), "The site answered with a captcha: “Prove your humanity”."},
	{regexp.MustCompile(`blocked by network security`), "The site refused the connection: “blocked by network security”."},
	{regexp.MustCompile(`captcha-delivery\.com`), "The site answered with a captcha from DataDome, a service that blocks bots."},
	{regexp.MustCompile(`Not logged into`), "The tool stopped before reading the page: it wants a browser logged in to the site."},
	{regexp.MustCompile(`Performing security verification`), "Cloudflare kept it on the waiting page: “Performing security verification”."},
	{regexp.MustCompile(`Just a moment\.\.\.`), "Cloudflare kept it on the waiting page: “Just a moment...”."},
	{regexp.MustCompile(`JavaScript is not available`), "The site sent an empty shell: “JavaScript is not available”."},
	{regexp.MustCompile(`amazon\.com/error/500`), "The site sent it to an error page instead of the product."},
	{regexp.MustCompile(`namedItem\("solution"\)`), "The site sent a JavaScript puzzle, which takes a browser to solve."},
	{regexp.MustCompile(`"ok": true.*"text": null`), "The tool reported success, but the text it returned was empty."},
	{regexp.MustCompile(`Fetched \([45]\d\d\)`), "The site answered with an error instead of the page."}, // scrapling saves that page and calls it a success
}

// wall names what stood in the way, or "" when it is a refusal we don't know yet.
func wall(out string) string {
	for _, w := range walls {
		if w.sign.MatchString(out) {
			return w.says
		}
	}
	return ""
}
