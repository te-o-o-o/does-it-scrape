package main

import "regexp"

// walls are the refusals we have met. What a result says about a failure comes
// from this list, never from the raw output: that holds the site's content.
var walls = []struct {
	sign *regexp.Regexp
	says string
	tool bool // the tool gave up by itself, the site refused nothing
}{
	{regexp.MustCompile(`Prove your humanity`), "The site answered with a captcha: “Prove your humanity”.", false},
	{regexp.MustCompile(`blocked by network security`), "The site refused the connection: “blocked by network security”.", false},
	{regexp.MustCompile(`captcha-delivery\.com`), "The site answered with a captcha from DataDome, a service that blocks bots.", false},
	{regexp.MustCompile(`errors(\.|&#46;)edgesuite(\.|&#46;)net`), "The site refused access through Akamai, a service that blocks bots.", false},
	{regexp.MustCompile(`Powered and protected by\s+(!\[Akamai\]|<img[^>]*akamai)`), "The site kept it on the waiting page of Akamai, a service that blocks bots.", false},
	{regexp.MustCompile(`Not logged in ?to`), "The tool stopped before reading the page: it wants a browser logged in to the site.", true},
	{regexp.MustCompile(`None of the sources in --search can run here`), "The tool refused to start: it wants an account or a key for this site.", true},
	{regexp.MustCompile(`site search is blocked for this network`), "Reddit refused its searches: “HTTP 403: Blocked”.", false},
	{regexp.MustCompile(`OSS discovery via none: 0 urls`), "Without a key, it found no web search to use and brought back no video.", true},
	{regexp.MustCompile(`Performing security verification`), "Cloudflare kept it on the waiting page: “Performing security verification”.", false},
	{regexp.MustCompile(`Just a moment\.\.\.`), "Cloudflare kept it on the waiting page: “Just a moment...”.", false},
	{regexp.MustCompile(`JavaScript is not available`), "The site sent an empty shell: “JavaScript is not available”.", false},
	{regexp.MustCompile(`amazon\.com/error/500`), "The site sent it to an error page instead of the product.", false},
	{regexp.MustCompile(`Click the button below to continue shopping|Cliquez sur le bouton ci-dessous pour continuer vos achats`), "Amazon asked for a click before showing the page.", false},
	{regexp.MustCompile(`/authwall\?trk=`), "LinkedIn sent it to its sign-in page.", false},
	{regexp.MustCompile(`Login • Instagram|Log into Instagram`), "Instagram showed its login page instead of the content.", false},
	{regexp.MustCompile(`namedItem\("solution"\)`), "The site sent a JavaScript puzzle, which takes a browser to solve.", false},
	{regexp.MustCompile(`"ok": true.*"text": null`), "The tool reported success, but the text it returned was empty.", true},
	{regexp.MustCompile(`Fetched \([45]\d\d\)`), "The site answered with an error instead of the page.", false}, // scrapling saves that page and calls it a success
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

// refused tells whether one of wall's sentences is about the site itself.
func refused(says string) bool {
	for _, w := range walls {
		if w.says == says {
			return !w.tool
		}
	}
	return false
}
