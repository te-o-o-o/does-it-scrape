// does-it-scrape runs open-source scrapers in throwaway containers and checks
// that they bring back the facts we already know are on the page.
//
//	does-it-scrape run <tool> [-site youtube] [-cases] [-n 5]
//	does-it-scrape try <tool> <url>  send a scraper to any page, once
//	does-it-scrape try all <url>     send one after the other until one gets the page
//	does-it-scrape serve             open the page with scrapers it can really run
//	does-it-scrape update            test again what is new or older than a week
//	does-it-scrape approve <tool>    publish the changed verdicts update kept aside
//	does-it-scrape page              write index.html from the results
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type site struct {
	Name   string              `json:"name"`
	Checks map[string][]string `json:"checks"`          // check name -> facts its output must contain
	Links  map[string]string   `json:"links,omitempty"` // check name -> what the link of one item looks like, for lists that change: enoughLinks of them must be there
	Cases  []siteCase          `json:"cases,omitempty"` // the checks in the order we show them; the first one gives the site its verdict
}

type siteCase struct {
	ID   string `json:"id"` // a check name
	Name string `json:"name"`
}

type recipe struct {
	Repo    string                         `json:"repo"`
	Version string                         `json:"version"`
	Sites   map[string]map[string][]string `json:"sites"`   // site -> check name -> command
	Cases   map[string]map[string][]string `json:"cases"`   // same, for harder checks a visitor's link never goes through; an empty command: the tool was never made for it
	Parts   []string                       `json:"parts"`   // prints what the tool installed for itself, one "name version" a line
	Login   []string                       `json:"login"`   // sites the README says need an account
	Unnamed []string                       `json:"unnamed"` // sites the README never names: a failure is not a broken promise
}

type attempt struct {
	Outcome string   `json:"outcome"` // pass, partial, missing, error, timeout or unchecked
	Seconds float64  `json:"seconds"`
	Missing []string `json:"missing,omitempty"` // "check: fact"
	Bytes   int      `json:"bytes"`             // size of everything the tool printed
	Wall    string   `json:"wall,omitempty"`    // what stood in the way, when we recognise it
}

type result struct {
	Tool     string            `json:"tool"`
	Version  string            `json:"version"`
	Site     string            `json:"site"`
	Case     string            `json:"case,omitempty"` // empty for the check that gives the site its verdict
	Date     string            `json:"date"`
	Checks   []string          `json:"checks"`          // what was asked, since not every tool promises everything
	Parts    map[string]string `json:"parts,omitempty"` // what the tool installed for itself, and at which version
	Verdict  string            `json:"verdict"`         // works, unreliable, incomplete, needs-login, blocked or broken
	Attempts []attempt         `json:"attempts"`
}

var ( // the tests shorten them
	checkTimeout = 5 * time.Minute // scrapling needs up to 232 s to give up on Cloudflare: cut before, a refusal reads as a broken tool
	pause        = 4 * time.Second // between attempts: we test sites, we don't hammer them
)

// The largest real answer so far is 1.5 MB. A scraper runs unknown code: without
// a limit, one that never stops printing would fill the memory of the host.
const maxOutput = 20 << 20

// A browser on a heavy page takes about 1 GB and the VM has 4. Ten at once left
// it no memory: every attempt timed out, and the scraper took the blame.
const atOnce = 3

var toolName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 1 && args[0] == "page" {
		return page()
	}
	if len(args) == 1 && args[0] == "update" {
		return update()
	}
	if len(args) == 1 && args[0] == "serve" {
		return serve()
	}
	if len(args) > 1 && args[0] == "try" {
		return tryCommand(args[1:])
	}
	approving := len(args) == 2 && args[0] == "approve"
	if !approving && (len(args) < 2 || args[0] != "run") {
		return errors.New("usage: does-it-scrape run <tool> [-site name] [-cases] [-n attempts]\n       does-it-scrape try <tool> <url or topic> [-site name]\n       does-it-scrape try all <url>\n       does-it-scrape serve\n       does-it-scrape update\n       does-it-scrape approve <tool>\n       does-it-scrape page")
	}
	tool := args[1]
	if !toolName.MatchString(tool) {
		return fmt.Errorf("invalid tool name %q", tool)
	}
	if approving {
		return approve(tool)
	}
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	only := fs.String("site", "", "test this site only")
	cases := fs.Bool("cases", false, "test every case of the site, not only the first one")
	n := fs.Int("n", 5, "attempts per case")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	if *n < 1 {
		return errors.New("-n must be at least 1")
	}

	var rec recipe
	if err := readJSON(filepath.Join("tools", tool, "recipe.json"), &rec); err != nil {
		return err
	}
	var sites map[string]site
	if err := readJSON("sites.json", &sites); err != nil {
		return err
	}
	var keys []string
	for key := range plan(rec, sites) {
		id, name, _ := strings.Cut(key, ".")
		if *only == key || (*only == "" || *only == id) && (name == "" || *cases) {
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		return fmt.Errorf("%s has no recipe for site %q", tool, *only)
	}
	results, err := series(tool, rec, keys, *n, false)
	return errors.Join(err, save(results))
}

func save(results []result) error {
	var errs []error
	for _, r := range results {
		errs = append(errs, writeJSON(filepath.Join("results", r.Tool, r.Version, r.key()+".json"), r))
	}
	return errors.Join(errs...)
}

// key names a result and its file: "reddit", or "reddit.comments" for a case
// other than the first one.
func (r result) key() string { return strings.TrimSuffix(r.Site+"."+r.Case, ".") }

type job struct {
	site, check string
	cmd         []string
}

// plan gives each check of a recipe its own series, by the key of its result.
func plan(rec recipe, sites map[string]site) map[string]job {
	jobs := map[string]job{}
	for id, cmds := range rec.Sites {
		first := firstCheck(cmds, sites[id])
		for check, cmd := range cmds {
			key := id
			if check != first {
				key += "." + check
			}
			jobs[key] = job{id, check, cmd}
		}
		for check, cmd := range rec.Cases[id] {
			if len(cmd) > 0 {
				jobs[id+"."+check] = job{id, check, cmd}
			}
		}
	}
	return jobs
}

// firstCheck is the one that gives the site its verdict.
func firstCheck(cmds map[string][]string, s site) string {
	for _, c := range s.Cases {
		if cmds[c.ID] != nil {
			return c.ID
		}
	}
	return slices.Min(slices.Collect(maps.Keys(cmds)))
}

// series tests a tool n times on each key of its plan, at the version in rec.
// It saves nothing. What we could not check gives an error and no result. fresh
// installs the tool again first, so it gets the parts a new user gets today.
func series(tool string, rec recipe, keys []string, n int, fresh bool) ([]result, error) {
	var sites map[string]site
	if err := readJSON("sites.json", &sites); err != nil {
		return nil, err
	}
	for id, cmds := range rec.Sites {
		if len(cmds) == 0 {
			return nil, fmt.Errorf("recipe %s: site %s has no command", tool, id)
		}
	}
	jobs, bySite := plan(rec, sites), map[string][]string{}
	for key, j := range jobs { // a check without facts would pass everything
		if len(sites[j.site].wants(j.check)) == 0 {
			return nil, fmt.Errorf("sites.json has no facts for %s, check %q", j.site, j.check)
		}
		if j.check == searchCheck && searchable[j.site].url == nil {
			return nil, fmt.Errorf("search results on %s cannot be confirmed", j.site)
		}
		if slices.Contains(keys, key) {
			bySite[j.site] = append(bySite[j.site], key)
		}
	}
	image, unlock, err := prepare(context.Background(), tool, rec.Version, fresh, func(string) {})
	if err != nil {
		return nil, err
	}
	defer unlock()
	parts, err := partsOf(image, rec.Parts)
	if err != nil {
		return nil, err
	}

	// Sites are independent, so they run side by side; attempts on one site never do.
	room := make(chan struct{}, atOnce)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var errs []error
	var results []result
	for id, keys := range bySite {
		slices.Sort(keys)
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i, key := range keys {
				if i > 0 {
					time.Sleep(pause)
				}
				j := jobs[key]
				r := result{Tool: tool, Version: rec.Version, Site: id, Date: time.Now().UTC().Format(time.RFC3339), Checks: []string{j.check}, Parts: parts}
				if key != id {
					r.Case = j.check
				}
				for i := range n {
					if i > 0 {
						time.Sleep(pause)
					}
					room <- struct{}{}
					r.Attempts = append(r.Attempts, try(context.Background(), image, id, map[string][]string{j.check: j.cmd}, sites[id], writeLog(tool+"-"+rec.Version, id, i+1)))
					<-room
				}
				r.Verdict = verdict(r.Attempts, slices.Contains(rec.Login, id), slices.Contains(rec.Unnamed, id))
				mu.Lock()
				if slices.ContainsFunc(r.Attempts, func(a attempt) bool { return a.Outcome == "unchecked" }) {
					errs = append(errs, fmt.Errorf("%s: some attempts could not be checked, so there is no result", key))
				} else {
					results = append(results, r)
					fmt.Printf("%-19s %-12s", key, r.Verdict)
					for _, a := range r.Attempts {
						fmt.Printf("  %s %.1fs", a.Outcome, a.Seconds)
					}
					fmt.Println()
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return results, errors.Join(errs...)
}

// prepare starts the VM and installs the tool if needed. It tells step which
// slow part begins. No cleanup can start before unlock is called.
func prepare(ctx context.Context, tool, version string, fresh bool, step func(string)) (image string, unlock func(), err error) {
	step("starting")
	// Not tied to ctx: stopping Colima halfway could leave a broken VM.
	if out, err := exec.Command("./sandbox.sh").CombinedOutput(); err != nil {
		return "", nil, fmt.Errorf("sandbox: %w\n%s", err, out)
	}
	vm, err := vmDir()
	if err != nil {
		return "", nil, err
	}
	unlock, err = lock(vm, syscall.LOCK_SH) // waits for a cleanup to finish
	if err != nil {
		return "", nil, err
	}
	image = imageName(tool, version)
	if fresh || docker(ctx, nil, "image", "inspect", image) != nil {
		step("installing")
		var log bytes.Buffer
		args := []string{"build", "--build-arg", "VERSION=" + version, "-t", image}
		if fresh { // if this fails, the name stays on the image we had
			args = append(args, "--pull", "--no-cache")
		}
		if err := docker(ctx, &log, append(args, filepath.Join("tools", tool))...); err != nil {
			unlock()
			return "", nil, fmt.Errorf("%w: %w\n%s", errInstall, err, log.String())
		}
	}
	return image, unlock, nil
}

// writeLog keeps the raw output on this machine (gitignored): it holds the
// site's content. tool includes the version, so testing an old one again does
// not overwrite the new one's logs.
func writeLog(tool, id string, n int) func(string, []byte, []byte) {
	return func(check string, page, messages []byte) {
		_ = os.MkdirAll("logs", 0o755)
		_ = os.WriteFile(filepath.Join("logs", fmt.Sprintf("%s-%s-%s-%d.log", tool, id, check, n)), slices.Concat(page, messages), 0o600)
	}
}

// partsOf notes what the tool chose for itself: yt-dlp, a browser. We never
// choose for it, but a verdict that changes can come from there.
func partsOf(image string, cmd []string) (map[string]string, error) {
	if len(cmd) == 0 {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
	defer cancel()
	var out, messages bytes.Buffer
	err := dockerTo(ctx, &out, &messages, slices.Concat([]string{"run", "--rm"}, limits, []string{image}, cmd)...)
	parts := map[string]string{}
	for _, line := range strings.Split(out.String(), "\n") {
		if name, version, ok := strings.Cut(strings.TrimSpace(line), " "); ok {
			parts[name] = version
		}
	}
	if err != nil || len(parts) == 0 {
		return nil, fmt.Errorf("cannot read the parts of %s: %v\n%s", image, err, messages.String())
	}
	return parts, nil
}

// limits are the same for everything that runs in a container.
var limits = []string{"--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--memory", "2g", "--pids-limit", "256"}

// containers numbers the containers of this process.
var containers atomic.Int64

// try runs every check of a site once, each in a new container, and hands keep
// what the tool printed: the page, then its own messages.
func try(ctx context.Context, image, id string, cmds map[string][]string, s site, keep func(check string, page, messages []byte)) attempt {
	a := attempt{Outcome: "pass"}
	start := time.Now()
	for _, check := range slices.Sorted(maps.Keys(cmds)) {
		ctx, cancel := context.WithTimeout(ctx, checkTimeout)
		name := fmt.Sprintf("dis-%d-%d", os.Getpid(), containers.Add(1))
		var out, messages bytes.Buffer
		err := dockerTo(ctx, &out, &messages, slices.Concat([]string{"run", "--rm", "--name", name}, limits, []string{image}, cmds[check])...)
		timedOut := ctx.Err() != nil
		cancel()
		if timedOut { // killing the docker client leaves the container running
			_ = docker(context.Background(), nil, "rm", "-f", name)
		}
		keep(check, out.Bytes(), messages.Bytes())
		out.Write(messages.Bytes()) // a series looks for its facts, and for walls, in both

		var missing []string
		if check == searchCheck {
			if !timedOut && err == nil {
				ok, lookupErr := confirmed(out.String(), id)
				if lookupErr != nil {
					fmt.Fprintln(os.Stderr, "cannot confirm:", lookupErr)
					a.Outcome = "unchecked"
				} else if !ok {
					missing = []string{"no result confirmed by the site"}
				}
			}
		} else {
			missing = missingFacts(out.String(), s.Checks[check])
			if s.Links[check] != "" && !manyLinks(out.String(), s.Links[check]) {
				missing = append(missing, severalLinks)
			}
		}
		switch {
		case timedOut:
			a.Outcome = "timeout"
		case err != nil && a.Outcome != "timeout":
			a.Outcome = "error"
		case len(missing) > 0:
			if a.Outcome == "pass" {
				a.Outcome = "missing"
				if check != searchCheck && slices.ContainsFunc(s.Checks[check], func(f string) bool { return !slices.Contains(missing, f) }) {
					a.Outcome = "partial"
				}
			}
			for _, m := range missing {
				a.Missing = append(a.Missing, check+": "+m)
			}
		}
		a.Bytes += out.Len()
		if a.Outcome != "pass" && a.Wall == "" {
			a.Wall = wall(out.String())
		}
	}
	a.Seconds = float64(time.Since(start).Milliseconds()) / 1000
	return a
}

var (
	unescape = strings.NewReplacer(`\n`, " ", `\r`, " ", `\t`, " ", `\"`, `"`, "’", "'")
	unicodes = regexp.MustCompile(`(?:\\u[0-9a-fA-F]{4})+`)
)

// norm makes a text and the same text inside JSON or HTML output comparable.
func norm(s string) string {
	s = unicodes.ReplaceAllStringFunc(s, func(e string) string {
		var r string
		if json.Unmarshal([]byte(`"`+e+`"`), &r) != nil {
			return e
		}
		return r
	})
	return strings.ToLower(strings.Join(strings.Fields(unescape.Replace(html.UnescapeString(s))), " "))
}

// missingFacts compares text without caring about line breaks, case, JSON
// escapes or curly quotes: a tool must not fail on its formatting.
func missingFacts(out string, facts []string) []string {
	out = norm(out)
	var missing []string
	for _, f := range facts {
		if !strings.Contains(out, norm(f)) {
			missing = append(missing, f)
		}
	}
	return missing
}

// Comments and lists change every hour, so no sentence in them is a lasting
// fact. Their links are: a menu or a sign-in page does not hold several.
const enoughLinks, severalLinks = 3, "3 different links"

func manyLinks(out, shape string) bool {
	found := map[string]bool{}
	for _, link := range regexp.MustCompile(shape).FindAllString(strings.ReplaceAll(out, `\/`, "/"), -1) {
		found[link] = true
	}
	return len(found) >= enoughLinks
}

// verdict never calls a tool broken for lacking an account its README asks for:
// we test without one.
func verdict(as []attempt, login, unnamed bool) string {
	ok := 0
	for _, a := range as {
		if a.Outcome == "pass" {
			ok++
		}
	}
	switch ok {
	case len(as):
		return "works"
	case 0:
		if slices.ContainsFunc(as, func(a attempt) bool { return a.Outcome == "partial" }) {
			return "incomplete" // some of the facts, never all of them
		}
		if login {
			return "needs-login"
		}
		if unnamed {
			return "blocked"
		}
		if !slices.ContainsFunc(as, func(a attempt) bool { return !refused(a.Wall) }) {
			return "blocked" // promised, but the site turned it away each time: that depends on the connection too
		}
		return "broken"
	}
	return "unreliable"
}

func imageName(tool, version string) string { return "dis/" + tool + ":" + version }

// vmDir is where Colima keeps our VM.
func vmDir() (string, error) {
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".colima", "does-it-scrape"), err
}

// capped keeps the first maxOutput bytes and drops the rest. It never fails: an
// error would stop the docker client and leave its container running. The buffer
// is not embedded: io.Copy would find its ReadFrom and go around the limit.
type capped struct{ kept *bytes.Buffer }

func (c capped) Write(p []byte) (int, error) {
	c.kept.Write(p[:min(len(p), max(0, maxOutput-c.kept.Len()))])
	return len(p), nil
}

func docker(ctx context.Context, out *bytes.Buffer, args ...string) error {
	return dockerTo(ctx, out, out, args...)
}

func dockerTo(ctx context.Context, out, messages *bytes.Buffer, args ...string) error {
	vm, err := vmDir()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "docker", args...)
	// Always our own VM, whatever Docker context the user has active.
	cmd.Env = append(os.Environ(), "DOCKER_HOST=unix://"+filepath.Join(vm, "docker.sock"))
	if out != nil {
		cmd.Stdout, cmd.Stderr = capped{out}, capped{messages} // equal when both are the same buffer: Go then writes to it from one place
	}
	return cmd.Run()
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}
