package main

import (
	"errors"
	"slices"
	"syscall"
	"testing"
)

func TestUnused(t *testing.T) {
	images := []string{"dis/curl:8.23.0", "dis/curl:8.24.0", "python:3.13-slim-bookworm", "<none>:<none>"}
	got := unused(images, []string{"dis/curl:8.24.0"})
	if want := []string{"dis/curl:8.23.0", "python:3.13-slim-bookworm"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestLock(t *testing.T) {
	dir := t.TempDir()
	first, err := lock(dir, syscall.LOCK_SH)
	if err != nil {
		t.Fatal(err)
	}
	second, err := lock(dir, syscall.LOCK_SH|syscall.LOCK_NB)
	if err != nil {
		t.Fatal("two tests must be able to run together:", err)
	}
	first()
	if _, err := lock(dir, syscall.LOCK_EX|syscall.LOCK_NB); !errors.Is(err, syscall.EWOULDBLOCK) {
		t.Error("cleanup must not start while a test runs, got", err)
	}
	second()
	alone, err := lock(dir, syscall.LOCK_EX|syscall.LOCK_NB)
	if err != nil {
		t.Fatal("cleanup must start once the tests are done:", err)
	}
	alone()
}
