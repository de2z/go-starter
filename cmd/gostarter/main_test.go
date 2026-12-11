package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun_OK(t *testing.T) {
	var stdout, stderr bytes.Buffer
	target := filepath.Join(t.TempDir(), "shop")

	err := run([]string{"new", "-module", "github.com/x/shop", "-template", "chi", target}, &stdout, &stderr)

	if err != nil {
		t.Fatalf("run() error = %v\nstderr: %s", err, stderr.String())
	}

	if !strings.Contains(stdout.String(), "would generate shop (chi)") {
		t.Errorf("stdout = %q", stdout.String())
	}
}

func TestRun_NoArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer

	err := run(nil, &stdout, &stderr)

	if err == nil {
		t.Fatal("run() error = nil, want error")
	}
	if !strings.Contains(stderr.String(), "usage") {
		t.Errorf("stdout = %q", stdout.String())
	}
}

func TestRun_UnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer

	err := run([]string{"init"}, &stdout, &stderr)

	if err == nil {
		t.Fatal("run() error = nil, want error")
	}
}

func TestRun_MissingModule(t *testing.T) {
	var stdout, stderr bytes.Buffer
	target := filepath.Join(t.TempDir(), "shop")

	err := run([]string{"new", target, "-module", "x"}, &stdout, &stderr)

	if err == nil {
		t.Fatal("run() error = nil, want error")
	}
}
func TestRun_FlagAfterName(t *testing.T) {
	var stdout, stderr bytes.Buffer
	target := filepath.Join(t.TempDir(), "shop")

	err := run([]string{"new", target, "-module", "x"}, &stdout, &stderr)

	if err == nil {
		t.Fatal("run() error = nil, want error")
	}
}

func TestRun_UnknownTemplate(t *testing.T) {
	var stdout, stderr bytes.Buffer
	target := filepath.Join(t.TempDir(), "shop")

	err := run([]string{"new", "-module", "x", "-template", "chii", target}, &stdout, &stderr)

	if err == nil {
		t.Fatal("run() error = nil, want error")
	}
}
