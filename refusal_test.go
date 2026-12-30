package main

import (
	"strings"
	"testing"
)

// Short extracts of what scrapers really brought back on 2026-12-30.
func TestUnknownPage(t *testing.T) {
	const shop = "https://shop.test/pd/Samsung-Built-In-Dishwasher/5014"
	wrap := func(title, text string) string {
		return `{"ok": true, "items": [{"title": "` + title + `", "url": "` + shop + `", "text": "` + text + `"}]}`
	}
	for name, c := range map[string]struct{ link, text, want string }{
		"right page":            {shop, "# Samsung 24-inch built-in dishwasher\nStainless steel, 48 dBA, in stock and ready to ship.", "works"},
		"right page, in JSON":   {shop, wrap("Samsung dishwasher", "Stainless steel, built to last, 48 dBA, in stock and ready to ship."), "works"},
		"accents":               {"https://shop.test/bibliotheques/", "Toutes nos bibliothèques, pour ranger vos livres et décorer votre salon.", "works"},
		"long page on refusals": {"https://docs.test/status/forbidden", strings.Repeat("Forbidden: the server says access denied. ", 40), "works"},

		"Akamai":               {shop, "Access Denied\nYou don't have permission to access this.\nhttps&#58;&#47;&#47;errors&#46;edgesuite&#46;net&#47;18", "blocked"},
		"Akamai, waiting":      {shop, "Powered and protected by\n![Akamai](https://www.akamai.com/akamai-logo1.svg)\n[Privacy](https://www.akamai.com/privacy)", "blocked"},
		"refusal we know":      {shop, "Robot or human? Activate and hold the button to confirm that you’re human. Thank you!", "blocked"},
		"refusal, in JSON":     {shop, wrap("Access Denied", "You cannot open this page from where you are. Contact the owner of the site."), "blocked"},
		"almost nothing":       {shop, "<script>var a = 1</script><div id=root></div>Protected by Someone", "blocked"},
		"almost nothing, JSON": {shop, wrap("", "Protected by Someone"), "blocked"},

		"refusal nobody has met": {shop, "Sorry! Something went wrong on our end. Please go back and try again, or visit our home page.", "check"},
		"it repeats the address": {shop, "Sorry! Something went wrong on our end with " + shop + " so please go back and try again later.", "check"},
		"no word in the address": {"https://example.com", "This domain is for use in documentation examples without needing permission.", "check"},
	} {
		got := trial{Text: c.text, attempt: attempt{Outcome: "pass", Wall: wall(c.text)}, Unsure: !mentions(c.text, c.link)}
		is := "works"
		if got.problem() != "" {
			is = "blocked"
		} else if got.Unsure {
			is = "check"
		}
		if is != c.want {
			t.Errorf("%s: got %s (%s), want %s", name, is, got.problem(), c.want)
		}
		if is == "blocked" && got.says() != got.problem() {
			t.Errorf("%s: it says %q, but the problem is %q", name, got.says(), got.problem())
		}
	}
	if got := (trial{Text: "ok", Judged: true, attempt: attempt{Outcome: "pass"}}).problem(); got != "" {
		t.Errorf("a page we checked needs no guess: %q", got)
	}
}
