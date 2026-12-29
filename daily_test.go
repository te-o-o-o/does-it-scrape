package main

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestSummary(t *testing.T) {
	if got := summary(nil, nil, false); got != "" {
		t.Errorf("nothing to do must stay silent, got %q", got)
	}
	got := summary(errors.New("curl: install failed\nlong log"), []string{"pending/curl.json", "pending/scrapling.json"}, true)
	want := "Failed: curl: install failed (logs/daily.log). To review: curl, scrapling. New results to commit"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPlist(t *testing.T) {
	b := string(plist("/tmp/a & b", "/tmp/a & b/does-it-scrape"))
	if !strings.Contains(b, "<string>/tmp/a &amp; b/does-it-scrape</string>") {
		t.Error("paths must be escaped")
	}
	for d := xml.NewDecoder(strings.NewReader(b)); ; {
		if _, err := d.Token(); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
	}
}
