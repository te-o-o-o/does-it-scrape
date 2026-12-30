package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"maps"
	"net"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

// trial is one scraper sent once to any page. It is never saved: only a full
// series on a page we know says something about a tool.
type trial struct {
	Tool     string   `json:"tool"`
	Version  string   `json:"version"`
	Site     string   `json:"site"` // empty when the page is on none of our sites
	Commands []string `json:"commands"`
	Judged   bool     `json:"judged"` // we knew what this page must contain, or the site told us
	Unsure   bool     `json:"unsure"` // nothing shows that this is the page asked for
	attempt
	Text string `json:"text"`
}

// The words our recipes search for: a trial puts its own topic in their place.
const recipeTopic = "Claude Code"

func isLink(arg string) bool {
	return strings.HasPrefix(arg, "https://") || strings.HasPrefix(arg, "http://")
}

func linkOf(cmd []string) string {
	if i := slices.IndexFunc(cmd, isLink); i >= 0 {
		return cmd[i]
	}
	return ""
}

// searches tells whether a tool takes a topic and never a link.
func searches(rec recipe) bool {
	for _, cmds := range rec.Sites {
		for _, cmd := range cmds {
			if linkOf(cmd) != "" {
				return false
			}
		}
	}
	return true
}

// publicLink refuses what is not a public page. This is for a clear message:
// the sandbox is what keeps scrapers away from the local network.
func publicLink(s string) (string, error) {
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || !strings.Contains(u.Hostname(), ".") {
		return "", errors.New("this is not a public web address")
	}
	if ip := net.ParseIP(u.Hostname()); ip != nil && (!ip.IsGlobalUnicast() || ip.IsPrivate()) {
		return "", errors.New("this address is on a private network")
	}
	return u.String(), nil
}

var hosts = map[string]*regexp.Regexp{
	"youtube":   regexp.MustCompile(`(^|\.)(youtube\.com|youtu\.be)$`),
	"github":    regexp.MustCompile(`^(www\.)?github\.com$`),
	"reddit":    regexp.MustCompile(`(^|\.)(reddit\.com|redd\.it)$`),
	"x":         regexp.MustCompile(`(^|\.)(x|twitter)\.com$`),
	"amazon":    regexp.MustCompile(`(^|\.)amazon\.(com|[a-z]{2}|com?\.[a-z]{2})$`),
	"tiktok":    regexp.MustCompile(`(^|\.)tiktok\.com$`),
	"instagram": regexp.MustCompile(`(^|\.)instagram\.com$`),
	"linkedin":  regexp.MustCompile(`(^|\.)linkedin\.com$`),
}

func siteOf(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	for id, host := range hosts {
		if host.MatchString(strings.ToLower(u.Hostname())) {
			return id
		}
	}
	return ""
}

// aim turns the recipe into the commands for this input. A link on a site we
// don't have, or that the recipe lacks, gets the tool's general command: the one
// for the control page. known is true for our own test pages.
func aim(rec recipe, input, site string) (id string, cmds map[string][]string, known bool, err error) {
	cmds = map[string][]string{}
	if searches(rec) {
		input = strings.TrimSpace(input)
		if input == "" || strings.HasPrefix(input, "-") {
			return "", nil, false, errors.New("type a topic to search for")
		}
		if rec.Sites[site] == nil {
			return "", nil, false, fmt.Errorf("this scraper searches a topic, choose where with -site: %s", strings.Join(slices.Sorted(maps.Keys(rec.Sites)), ", "))
		}
		for check, cmd := range rec.Sites[site] {
			i := slices.Index(cmd, recipeTopic)
			if i < 0 {
				return "", nil, false, fmt.Errorf("the recipe for %s does not search %q", site, recipeTopic)
			}
			cmds[check] = slices.Clone(cmd)
			cmds[check][i] = input
		}
		return site, cmds, true, nil // a search is confirmed by the site itself
	}

	link, err := publicLink(input)
	if err != nil {
		return "", nil, false, err
	}
	for id, all := range rec.Sites { // our own page: the same commands as the test
		for check, cmd := range all {
			if linkOf(cmd) == link {
				cmds[check] = cmd
			}
		}
		if len(cmds) > 0 {
			return id, cmds, true, nil
		}
	}
	id = siteOf(link)
	from := rec.Sites[id]
	if from == nil {
		from = rec.Sites["control"]
	}
	for check, cmd := range from {
		if i := slices.IndexFunc(cmd, isLink); i >= 0 {
			cmds[check] = slices.Clone(cmd)
			cmds[check][i] = link
		}
	}
	if len(cmds) == 0 {
		return "", nil, false, errors.New("we have no command to send this scraper to that page")
	}
	return id, cmds, false, nil
}

// runTrial tells step what it is doing: starting, installing, then running.
func runTrial(ctx context.Context, tool, input, site string, step func(string)) (trial, error) {
	t := trial{Tool: tool}
	if !toolName.MatchString(tool) {
		return t, fmt.Errorf("invalid tool name %q", tool)
	}
	var rec recipe
	if err := readJSON(filepath.Join("tools", tool, "recipe.json"), &rec); err != nil {
		return t, err
	}
	var sites map[string]struct{ Checks map[string][]string }
	if err := readJSON("sites.json", &sites); err != nil {
		return t, err
	}
	id, cmds, known, err := aim(rec, input, site)
	if err != nil {
		return t, err
	}
	t.Version, t.Site, t.Judged = rec.Version, id, known
	for _, check := range slices.Sorted(maps.Keys(cmds)) {
		t.Commands = append(t.Commands, shown(cmds[check]))
	}
	image, unlock, err := prepare(ctx, tool, rec.Version, step)
	if err != nil {
		return t, errors.Join(ctx.Err(), err)
	}
	defer unlock()
	step("running")
	var facts map[string][]string
	if known {
		facts = sites[id].Checks
	}
	var text, messages strings.Builder
	t.attempt = try(ctx, image, id, cmds, facts, func(_ string, page, said []byte) { text.Write(page); messages.Write(said) })
	if ctx.Err() != nil {
		return t, ctx.Err()
	}
	t.Text = printable(text.String())
	if !known { // nobody checked this page: a refusal must still be visible
		t.Wall = wall(t.Text + "\n" + messages.String())
		link := linkOf(slices.Collect(maps.Values(cmds))[0])
		t.Unsure = !mentions(t.Text, link)
		if proofs[id] != nil && t.Outcome == "pass" { // on these the words of the address are not enough: a menu can hold them
			t.Unsure = !proven(id, link, t.Text)
			if !t.Unsure { // a page about captchas is not a captcha
				t.Judged, t.Wall = true, ""
			}
		}
	}
	if t.Outcome == "error" || t.Outcome == "timeout" { // what the scraper said is then all there is to read
		t.Text += printable(messages.String())
	}
	return t, nil
}

var colours = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// printable drops colours and control characters: a page could use them to act
// on the terminal.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if r != '\n' && r != '\t' && unicode.IsControl(r) {
			return -1
		}
		return r
	}, colours.ReplaceAllString(strings.ToValidUTF8(s, ""), ""))
}

// says puts an outcome in words, for a page we know and for any other.
func (t trial) says() string {
	switch {
	case t.Outcome == "error":
		return "The scraper stopped with an error. It may not read this kind of page."
	case t.Outcome == "timeout":
		return "No answer in time."
	case t.Outcome == "unchecked":
		return "Something came back, but the site did not confirm it."
	case !t.Judged && t.problem() != "":
		return t.problem()
	case !t.Judged:
		if t.Unsure {
			return "Something came back, but nothing shows that it is the right page. Check the text."
		}
		return "The text matches the address. We don't know this page, so check that nothing is missing."
	case t.Outcome == "pass":
		return "The expected data came back."
	case t.Outcome == "partial":
		return "Only part of the expected data came back."
	}
	return "Something came back, without the expected data."
}

// tryCommand prints the text on stdout and the rest on stderr, so the text can
// be piped.
func tryCommand(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: does-it-scrape try <tool> <url or topic> [-site name]")
	}
	fs := flag.NewFlagSet("try", flag.ContinueOnError)
	site := fs.String("site", "", "where to search, for a tool that takes a topic")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected %q: put quotes around the url or the topic", fs.Arg(0))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	step := func(tool, s string) { fmt.Fprintf(os.Stderr, "%s: %s...\n", tool, s) }
	var t trial
	var err error
	if args[0] == "all" {
		var tools []string
		if tools, err = line(args[1], nil); err == nil {
			t, _, err = chain(ctx, runTrial, tools, args[1], step, func(tool, why string) { fmt.Fprintf(os.Stderr, "%s failed: %s\n", tool, why) })
		}
	} else {
		t, err = runTrial(ctx, args[0], args[1], *site, func(s string) { step(args[0], s) })
	}
	if err != nil {
		return err
	}
	fmt.Println(t.Text)
	fmt.Fprintf(os.Stderr, "\n%s\n  command  %s\n  time     %s\n  size     %d bytes\n", t.says(), strings.Join(t.Commands, "\n           "),
		time.Duration(t.Seconds*float64(time.Second)).Round(100*time.Millisecond), t.Bytes)
	if t.Wall != "" {
		fmt.Fprintln(os.Stderr, "  in the way ", t.Wall)
	}
	return nil
}
