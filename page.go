package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// card is what the page says about a tool besides its results.
type card struct {
	Stars   int               `json:"stars"`
	Promise string            `json:"promise"` // quoted from its README or GitHub description
	Notes   []string          `json:"notes"`
	How     map[string]string `json:"how"` // site -> how the tool gets the page; "*" for the others
}

type pageSite struct {
	ID string `json:"id"`
	site
}

type pageTool struct {
	Name    string   `json:"name"`
	Repo    string   `json:"repo"`
	Version string   `json:"version"`
	Unnamed []string `json:"unnamed"` // sites its README never names
	card
	Commands map[string][]string `json:"commands"` // site -> what we ran
	Results  map[string]result   `json:"results"`  // site -> its series; a site without one was not tested
}

type pageData struct {
	Live    bool       `json:"live"`            // served by "serve": the page can run a scraper
	Order   orders     `json:"order,omitempty"` // with live: who a chain tries, in order
	Counted string     `json:"counted"`         // when the stars were counted
	Sites   []pageSite `json:"sites"`
	Tools   []pageTool `json:"tools"`
}

// A shorter series is a trial run: too little to call someone's project broken.
const minAttempts = 5

const dataSlot = "/*DATA*/null"

// page writes index.html: web/index.html with the results inside, so it opens
// from disk and can be hosted anywhere.
func page() error {
	tmpl, err := os.ReadFile(filepath.Join("web", "index.html"))
	if err != nil {
		return err
	}
	data, err := loadPage()
	if err != nil {
		return err
	}
	out, err := fill(tmpl, data)
	if err != nil {
		return err
	}
	if err := os.WriteFile("index.html", out, 0o644); err != nil {
		return err
	}
	fmt.Printf("index.html: %d tools, %d sites\n", len(data.Tools), len(data.Sites))
	return nil
}

// fill relies on encoding/json escaping <, > and &: no value can close the script.
func fill(tmpl []byte, data pageData) ([]byte, error) {
	if bytes.Count(tmpl, []byte(dataSlot)) != 1 {
		return nil, fmt.Errorf("web/index.html must contain %s once", dataSlot)
	}
	b, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return bytes.Replace(tmpl, []byte(dataSlot), b, 1), nil
}

// shown is a command as a visitor would type it. Scrapling only writes to a
// file, so its recipe goes through sh to print that file: not worth showing.
func shown(cmd []string) string {
	if len(cmd) > 4 && cmd[0] == "sh" {
		cmd = append([]string{"scrapling", "extract"}, cmd[4:]...)
	}
	words := slices.Clone(cmd)
	for i, w := range words {
		if strings.ContainsAny(w, " ?&") {
			words[i] = "'" + w + "'"
		}
	}
	return strings.Join(words, " ")
}

func loadPage() (pageData, error) {
	var data pageData
	if err := readJSON(filepath.Join("web", "cards.json"), &data); err != nil {
		return data, err
	}
	recipes, err := filepath.Glob(filepath.Join("tools", "*", "recipe.json"))
	if err != nil {
		return data, err
	}
	tested := map[string]int{}
	for _, path := range recipes {
		var rec recipe
		if err := readJSON(path, &rec); err != nil {
			return data, err
		}
		t := pageTool{Name: filepath.Base(filepath.Dir(path)), Repo: rec.Repo, Version: rec.Version, Unnamed: rec.Unnamed, Commands: map[string][]string{}, Results: map[string]result{}}
		if err := readJSON(filepath.Join("web", "cards", t.Name+".json"), &t.card); err != nil {
			return data, err
		}
		// Only the version in the recipe: an older series says nothing about this one.
		for id := range rec.Sites {
			var r result
			err := readJSON(filepath.Join("results", t.Name, rec.Version, id+".json"), &r)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return data, err
			}
			if len(r.Attempts) < minAttempts {
				fmt.Fprintf(os.Stderr, "left out: %s on %s, %d of %d attempts\n", t.Name, id, len(r.Attempts), minAttempts)
				continue
			}
			t.Results[id] = r
			for _, check := range r.Checks {
				t.Commands[id] = append(t.Commands[id], shown(rec.Sites[id][check]))
			}
			tested[id]++
		}
		if len(t.Results) == 0 {
			fmt.Fprintf(os.Stderr, "left out: %s, nothing to show yet\n", t.Name)
			continue
		}
		data.Tools = append(data.Tools, t)
	}
	slices.SortFunc(data.Tools, func(a, b pageTool) int { return b.Stars - a.Stars })

	var sites map[string]site
	if err := readJSON("sites.json", &sites); err != nil {
		return data, err
	}
	for id, s := range sites {
		if tested[id] > 0 {
			data.Sites = append(data.Sites, pageSite{id, s})
		}
	}
	slices.SortFunc(data.Sites, func(a, b pageSite) int {
		if d := tested[b.ID] - tested[a.ID]; d != 0 {
			return d
		}
		return strings.Compare(a.ID, b.ID)
	})
	return data, nil
}
