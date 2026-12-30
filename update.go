package main

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	staleAfter      = 7 * 24 * time.Hour
	casesStaleAfter = 30 * 24 * time.Hour // many more visits: not every week
)

// review is a series kept aside in pending/ because a verdict changed: a wrong
// one hurts someone's project, so a person reads the logs first.
type review struct {
	Previous string   `json:"previous"` // the version published now
	Version  string   `json:"version"`
	Changes  []string `json:"changes"`
	Results  []result `json:"results"`
}

func pendingPath(tool string) string { return filepath.Join("pending", tool+".json") }

// update tests the tools that have a new version or old results. One tool that
// fails does not stop the others.
func update() error {
	recipes, err := filepath.Glob(filepath.Join("tools", "*", "recipe.json"))
	if err != nil {
		return err
	}
	var errs []error
	for _, path := range recipes {
		tool := filepath.Base(filepath.Dir(path))
		if err := updateTool(tool); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", tool, err))
		}
		errs = append(errs, cleanup()) // after each one: the disk cannot hold every tool twice
	}
	return errors.Join(errs...)
}

func updateTool(tool string) error {
	if _, err := os.Stat(pendingPath(tool)); err == nil {
		fmt.Printf("%s: waiting for your review in %s\n", tool, pendingPath(tool))
		return nil
	}
	var rec recipe
	if err := readJSON(filepath.Join("tools", tool, "recipe.json"), &rec); err != nil {
		return err
	}
	var sites map[string]site
	if err := readJSON("sites.json", &sites); err != nil {
		return err
	}
	// Only what is already published: a first series is done by hand.
	old := map[string]result{}
	var ids []string
	for id := range plan(rec, sites) {
		var r result
		err := readJSON(filepath.Join("results", tool, rec.Version, id+".json"), &r)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		old[id] = r
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		fmt.Printf("%s: no results yet, start with: does-it-scrape run %s\n", tool, tool)
		return nil
	}
	slices.Sort(ids)

	latest, err := latestVersion(tool, rec.Repo)
	if err != nil {
		return err
	}
	if latest == rec.Version && !stale(old, time.Now()) {
		fmt.Printf("%s: %s is up to date\n", tool, latest)
		return nil
	}
	if latest == rec.Version { // a new version tests everything again
		ids = slices.DeleteFunc(ids, func(key string) bool {
			return old[key].Case != "" && !stale(map[string]result{key: old[key]}, time.Now())
		})
	}
	fmt.Printf("%s: testing %s (published: %s)\n", tool, latest, rec.Version)
	next := rec
	next.Version = latest
	results, err := series(tool, next, ids, minAttempts, true)
	if err != nil {
		return fmt.Errorf("old results kept: %w", err)
	}
	if slices.ContainsFunc(results, func(r result) bool { return r.Site == "control" && r.Verdict != "works" }) {
		return errors.New("old results kept: the control page failed, so the problem may be ours")
	}

	var changed []string
	for _, r := range results {
		if r.Verdict != old[r.key()].Verdict {
			changed = append(changed, r.key())
		}
	}
	again := map[string]result{}
	if len(changed) > 0 && latest != rec.Version {
		fmt.Printf("%s: testing %s again on %s\n", tool, rec.Version, strings.Join(changed, ", "))
		before, err := series(tool, rec, changed, minAttempts, false)
		if err != nil { // the new results are still worth a review
			fmt.Fprintln(os.Stderr, tool+":", err)
		}
		for _, r := range before {
			again[r.key()] = r
		}
	}
	rev := review{Previous: rec.Version, Version: latest, Results: results}
	for _, r := range results {
		if was := old[r.key()].Verdict; r.Verdict != was {
			before := again[r.key()]
			if latest == rec.Version {
				before = old[r.key()]
			}
			rev.Changes = append(rev.Changes, fmt.Sprintf("%s: %s -> %s, %s", r.key(), was, r.Verdict, cause(rec.Version, latest, was, r.Verdict, again[r.key()].Verdict, moved(before.Parts, r.Parts))))
		} else if why := unready(r); why != "" {
			rev.Changes = append(rev.Changes, r.key()+": "+why)
		}
	}
	if len(rev.Changes) == 0 {
		return publish(tool, rev)
	}
	if err := writeJSON(pendingPath(tool), rev); err != nil {
		return err
	}
	fmt.Printf("%s: nothing published, these need your review:\n  %s\nRead logs/%s-*, then run: does-it-scrape approve %s\nTo refuse, delete %s\n",
		tool, strings.Join(rev.Changes, "\n  "), tool, tool, pendingPath(tool))
	return nil
}

func stale(rs map[string]result, now time.Time) bool {
	for _, r := range rs {
		t, err := time.Parse(time.RFC3339, r.Date)
		limit := staleAfter
		if r.Case != "" {
			limit = casesStaleAfter
		}
		if err != nil || now.Sub(t) > limit {
			return true
		}
	}
	return false
}

// cause compares with what the old version gets today. again is "" when it was
// not tested, parts is what moved inside the tool, or "".
func cause(from, to, was, now, again, parts string) string {
	switch {
	case from == to && parts != "":
		return "same version, but not the same parts (" + parts + "), so the cause is unclear"
	case from == to:
		return "same version, so the site or the connection changed"
	case again == "":
		return from + " could not be tested again, so the cause is unknown"
	case again == now:
		return from + " now gets the same, so the site or the connection changed"
	case again == was && parts != "":
		return from + " still gets the old verdict, so the new version changed it, or one of its parts (" + parts + ")"
	case again == was:
		return from + " still gets the old verdict, so the new version changed it"
	}
	return from + " now gets " + again + ", so the cause is unclear"
}

// moved lists the parts that are not the same in two installs.
func moved(before, after map[string]string) string {
	if before == nil && after != nil {
		return "those of the last test were not noted"
	}
	var list []string
	for _, name := range slices.Sorted(maps.Keys(after)) {
		if before[name] != after[name] {
			list = append(list, fmt.Sprintf("%s %s -> %s", name, cmp.Or(before[name], "none"), after[name]))
		}
	}
	return strings.Join(list, ", ")
}

// unready says why a result cannot go on the page yet, or "".
func unready(r result) string {
	if r.Case != "" && r.Verdict == "incomplete" {
		return "" // the page came back without the harder part: that is the answer
	}
	if r.Verdict == "incomplete" {
		return "the page cannot show the verdict incomplete yet"
	}
	if r.Verdict != "works" && !slices.ContainsFunc(r.Attempts, func(a attempt) bool { return a.Wall != "" }) {
		return "failed for a reason we don't know: read the log, add it to wall.go and test again"
	}
	return ""
}

func approve(tool string) error {
	var rev review
	if err := readJSON(pendingPath(tool), &rev); err != nil {
		return err
	}
	var rec recipe
	if err := readJSON(filepath.Join("tools", tool, "recipe.json"), &rec); err != nil {
		return err
	}
	if rec.Version != rev.Previous {
		return fmt.Errorf("the recipe moved from %s to %s since this test: delete %s and run update again", rev.Previous, rec.Version, pendingPath(tool))
	}
	for _, r := range rev.Results {
		if why := unready(r); why != "" {
			return fmt.Errorf("%s: %s", r.key(), why)
		}
	}
	if err := publish(tool, rev); err != nil {
		return err
	}
	return os.Remove(pendingPath(tool))
}

func publish(tool string, rev review) error {
	if err := save(rev.Results); err != nil {
		return err
	}
	if rev.Version != rev.Previous {
		// Replaced as text: writing the JSON again would lose its layout.
		if err := replaceOnce(filepath.Join("tools", tool, "recipe.json"), `"version": "`+rev.Previous+`"`, `"version": "`+rev.Version+`"`); err != nil {
			return err
		}
		if err := replaceOnce("README.md", "**"+tool+"** "+rev.Previous+" ", "**"+tool+"** "+rev.Version+" "); err != nil {
			return err
		}
		fmt.Printf("%s: now at %s, check that web/cards/%s.json is still true\n", tool, rev.Version, tool)
	}
	return page()
}

func replaceOnce(path, old, new string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if n := strings.Count(string(b), old); n != 1 {
		return fmt.Errorf("%s: found %q %d times instead of once", path, old, n)
	}
	return os.WriteFile(path, []byte(strings.Replace(string(b), old, new, 1)), 0o644)
}

// latestVersion follows the "latest release" page and not the API: the API
// allows 60 anonymous calls an hour, and the tests need them.
func latestVersion(tool, repo string) (string, error) {
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Get(repo + "/releases/latest")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	_, tag, ok := strings.Cut(resp.Request.URL.Path, "/releases/tag/")
	if !ok || resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("no latest release on %s (%s)", repo, resp.Status)
	}
	return version(tool, tag)
}

var versionShape = regexp.MustCompile(`^v?\d+(\.\d+)+$`)

// version turns a tag into the version we install: curl-8_24_0 is 8.24.0. Its
// shape is checked because it ends up in paths and in the image name.
func version(tool, tag string) (string, error) {
	v := strings.ReplaceAll(strings.TrimPrefix(tag, tool+"-"), "_", ".")
	if !versionShape.MatchString(v) {
		return "", fmt.Errorf("release %q does not look like a version", tag)
	}
	return v, nil
}
