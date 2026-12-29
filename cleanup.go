package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
)

// cleanup frees the VM's disk: 20 GB, and a scraper with its browser takes up
// to 4. The VM is only ours, so whatever no recipe or review names can go.
func cleanup() error {
	if docker(context.Background(), nil, "info") != nil {
		return nil // the VM is off, so nothing was tested
	}
	dir, err := vmDir()
	if err != nil {
		return err
	}
	unlock, err := lock(dir, syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		fmt.Println("cleanup: skipped, a test is running")
		return nil
	}
	if err != nil {
		return err
	}
	defer unlock()

	keep, err := imagesInUse()
	if err != nil {
		return err
	}
	var list bytes.Buffer
	if err := docker(context.Background(), &list, "image", "ls", "--format", "{{.Repository}}:{{.Tag}}"); err != nil {
		return fmt.Errorf("cleanup: %w\n%s", err, list.String())
	}
	// Containers first: a failed build leaves a stopped one, which holds its layers.
	cmds := [][]string{{"container", "prune", "-f"}}
	if old := unused(strings.Fields(list.String()), keep); len(old) > 0 {
		fmt.Println("cleanup: removing", strings.Join(old, ", "))
		cmds = append(cmds, append([]string{"image", "rm"}, old...))
	}
	cmds = append(cmds, []string{"image", "prune", "-f"})
	var errs []error
	for _, cmd := range cmds {
		var out bytes.Buffer
		if err := docker(context.Background(), &out, cmd...); err != nil {
			errs = append(errs, fmt.Errorf("cleanup: %w\n%s", err, out.String()))
		}
	}
	return errors.Join(errs...)
}

// imagesInUse lists the version of each recipe, and the one waiting for a review.
func imagesInUse() ([]string, error) {
	recipes, err := filepath.Glob(filepath.Join("tools", "*", "recipe.json"))
	if err != nil {
		return nil, err
	}
	var keep []string
	for _, path := range recipes {
		tool := filepath.Base(filepath.Dir(path))
		var rec recipe
		if err := readJSON(path, &rec); err != nil {
			return nil, err
		}
		keep = append(keep, imageName(tool, rec.Version))
		var rev review
		err := readJSON(pendingPath(tool), &rev)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		if err == nil {
			keep = append(keep, imageName(tool, rev.Version))
		}
	}
	return keep, nil
}

// unused leaves out untagged images: docker image prune takes care of them.
func unused(images, keep []string) []string {
	var old []string
	for _, name := range images {
		if !strings.Contains(name, "<") && !slices.Contains(keep, name) {
			old = append(old, name)
		}
	}
	return old
}

// lock keeps cleanup and tests apart, even in two terminals or two clones: they
// share the VM, so the lock is on its folder. Tests share it, cleanup wants it
// alone. The system releases it if we crash.
func lock(dir string, how int) (unlock func(), err error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), how); err != nil {
		f.Close()
		return nil, err
	}
	return func() { f.Close() }, nil
}
