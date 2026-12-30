package main

import (
	"strings"
	"testing"
)

const crawl4aiAd = `========================================================================
  Crawl4AI Cloud is live: the same crawler, hosted.
  1,000 free credits every month, no card.
  Get a key in 10 seconds:  https://crawl4ai.com/signin/?ref=pip
  The library stays open source, forever.   Hide this banner: CRAWL4AI_NO_CLOUD_NOTICE=1
========================================================================
`

func answer(text string) trial {
	return trial{Text: text, attempt: attempt{Outcome: "pass", Wall: wall(text)}}
}

// What four scrapers really brought back from a Lowe's product on 2026-12-30.
func TestAkamai(t *testing.T) {
	for tool, text := range map[string]string{
		"crawl4ai":    crawl4aiAd + "Powered and protected by\n![Akamai](https://www.akamai.com/site/ko/images/logo/akamai-logo1.svg)\n[Privacy](https://www.akamai.com/privacy)",
		"scrapling":   "[2026-12-30 10:20:37] INFO: Fetched (200) <GET https://www.lowes.com/pd/1> (referer: None)\nPowered and protected by\n\n![Akamai](https://www.akamai.com/site/ko/images/logo/akamai-logo1.svg)\n\n[Privacy](https://www.akamai.com/privacy)",
		"curl":        "<H1>Access Denied</H1>\nYou don't have permission to access this on this server.<P>\nReference&#32;&#35;18&#46;d1d0dd17\n<P>https&#58;&#47;&#47;errors&#46;edgesuite&#46;net&#47;18&#46;d1d0dd17</P>",
		"agent-reach": `{"ok": true, "items": [{"title": "Access Denied", "text": "You don't have permission to access this on this server.\nReference #18.c70e2017\n\nhttps://errors.edgesuite.net/18.c70e2017"}], "error": null}`,
	} {
		got := answer(text)
		if !strings.Contains(got.Wall, "Akamai") || !refused(got.Wall) {
			t.Errorf("%s: Akamai was not recognised", tool)
		}
		if got.says() != got.problem() {
			t.Errorf("%s: says %q, but the problem is %q", tool, got.says(), got.problem())
		}
	}
}

func TestHidden(t *testing.T) {
	page := "This domain is for use in documentation examples without needing permission. Avoid use in operations."
	for text, bad := range map[string]bool{
		crawl4aiAd + "Protected by Someone\n[Privacy](https://some.one/a/very/long/address/that/is/not/text)": true,
		"<html><script>" + strings.Repeat("var a = 1;", 50) + "</script><div id=root></div></html>":           true,
		"Access to this page has been denied because we believe you are using automation tools.":              true,
		"Verify you are human by completing the action below. " + page:                                        true,
		"# Example Domain\n" + page: false,
		crawl4aiAd + page:           false,
		strings.Repeat(page, 20) + " The server said: access denied.":                   false,
		"<html><script>" + strings.Repeat(`{"desc":"data"}`, 5000) + "</script></html>": false,
	} {
		if got := answer(text).problem(); (got != "") != bad {
			t.Errorf("%.60q: got %q, want a problem: %v", text, got, bad)
		}
	}
	known := answer("ok")
	known.Judged = true
	if got := known.problem(); got != "" {
		t.Errorf("a page we checked needs no guess: %q", got)
	}
}
