package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

const (
	agentLabel = "com.github.te-o-o-o.does-it-scrape"
	dailyLimit = 4 * time.Hour // launchd starts no new run while one hangs, so none may hang
)

// daily is update without anyone watching: it says what needs a person and
// turns the VM off. A missed day needs nothing special, since update looks at
// the age of the results.
func daily() error {
	fmt.Println("---", time.Now().Format(time.DateTime))
	if !online() {
		fmt.Println("no connection, next try tomorrow")
		return nil
	}
	done := make(chan error, 1)
	go func() { done <- update() }()
	var err error
	select {
	case err = <-done:
		err = errors.Join(err, stopVM())
	case <-time.After(dailyLimit):
		// The stuck test holds the lock, so the VM is stopped without asking.
		err = errors.Join(fmt.Errorf("stopped after %s", dailyLimit), colimaStop())
	}
	pending, globErr := filepath.Glob(pendingPath("*"))
	changed, gitErr := exec.Command("git", "status", "--porcelain", "results").Output()
	if msg := summary(err, pending, len(changed) > 0); msg != "" {
		fmt.Println(msg)
		err = errors.Join(err, notify(msg))
	}
	return errors.Join(err, globErr, gitErr)
}

// summary is what a person has to do, or "" when there is nothing.
func summary(err error, pending []string, changed bool) string {
	var parts []string
	if err != nil {
		first, _, _ := strings.Cut(err.Error(), "\n")
		parts = append(parts, "Failed: "+first+" (logs/daily.log)")
	}
	if len(pending) > 0 {
		var tools []string
		for _, path := range pending {
			tools = append(tools, strings.TrimSuffix(filepath.Base(path), ".json"))
		}
		parts = append(parts, "To review: "+strings.Join(tools, ", "))
	}
	if changed {
		parts = append(parts, "New results to commit")
	}
	return strings.Join(parts, ". ")
}

// notify passes the message as an argument, so it is never read as a script.
func notify(msg string) error {
	out, err := exec.Command("osascript", "-e", "on run argv", "-e", `display notification (item 1 of argv) with title "does-it-scrape"`, "-e", "end run", msg).CombinedOutput()
	if err != nil {
		return fmt.Errorf("notification: %w %s", err, out)
	}
	return nil
}

// online waits a little: right after the Mac wakes up, there is no network yet.
func online() bool {
	for range 12 {
		conn, err := net.DialTimeout("tcp", "github.com:443", 5*time.Second)
		if err == nil {
			conn.Close()
			return true
		}
		time.Sleep(10 * time.Second)
	}
	return false
}

// stopVM leaves the VM on when a test started by hand still runs in it.
func stopVM() error {
	dir, err := vmDir()
	if err != nil {
		return err
	}
	unlock, err := lock(dir, syscall.LOCK_EX|syscall.LOCK_NB)
	switch {
	case errors.Is(err, fs.ErrNotExist): // never started
		return nil
	case errors.Is(err, syscall.EWOULDBLOCK):
		fmt.Println("VM left on, a test is running")
		return nil
	case err != nil:
		return err
	}
	defer unlock()
	return colimaStop()
}

func colimaStop() error {
	if out, err := exec.Command("colima", "stop", "--profile", "does-it-scrape").CombinedOutput(); err != nil {
		return fmt.Errorf("the VM did not stop: %w\n%s", err, out)
	}
	return nil
}

// schedule asks launchd to run daily, or to forget it.
func schedule(on bool) error {
	if runtime.GOOS != "darwin" {
		return errors.New("schedule uses launchd, so it works on macOS only")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	path := filepath.Join(home, "Library", "LaunchAgents", agentLabel+".plist")
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	_ = exec.Command("launchctl", "bootout", domain+"/"+agentLabel).Run() // fails when it is not loaded
	if !on {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		fmt.Println("no more daily run")
		return nil
	}

	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	bin := filepath.Join(dir, "does-it-scrape")
	if _, err := os.Stat(bin); err != nil {
		return fmt.Errorf("run go build in this folder first: %w", err)
	}
	for _, d := range []string{"logs", filepath.Dir(path)} { // launchd does not create them
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	if err := os.WriteFile(path, plist(dir, bin), 0o644); err != nil {
		return err
	}
	if out, err := exec.Command("launchctl", "bootstrap", domain, path).CombinedOutput(); err != nil {
		return fmt.Errorf("launchctl: %w %s", err, out)
	}
	fmt.Printf("runs every day at 10:00 and when you log in, starting now\nlog: %s\nto stop: does-it-scrape schedule off\n", filepath.Join(dir, "logs", "daily.log"))
	return nil
}

// plist runs at 10:00, or on wake if the Mac was asleep. launchd forgets a run
// missed while the Mac was off, hence RunAtLoad. caffeinate keeps the Mac awake
// during the tests, and launchd's own PATH lacks Homebrew.
func plist(dir, bin string) []byte {
	esc := func(s string) string {
		var b bytes.Buffer
		_ = xml.EscapeText(&b, []byte(s))
		return b.String()
	}
	return []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Label</key><string>` + agentLabel + `</string>
  <key>ProgramArguments</key><array><string>/usr/bin/caffeinate</string><string>-i</string><string>` + esc(bin) + `</string><string>daily</string></array>
  <key>WorkingDirectory</key><string>` + esc(dir) + `</string>
  <key>EnvironmentVariables</key><dict><key>PATH</key><string>/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin</string></dict>
  <key>StartCalendarInterval</key><dict><key>Hour</key><integer>10</integer><key>Minute</key><integer>0</integer></dict>
  <key>RunAtLoad</key><true/>
  <key>StandardOutPath</key><string>` + esc(filepath.Join(dir, "logs", "daily.log")) + `</string>
  <key>StandardErrorPath</key><string>` + esc(filepath.Join(dir, "logs", "daily.log")) + `</string>
</dict></plist>
`)
}
