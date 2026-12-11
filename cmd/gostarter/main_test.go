package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun_OK(t *testing.T) {
	var stdout, stderr bytes.Buffer
	target := filepath.Join(t.TempDir(), "shop")

	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}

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
		t.Errorf("stdout = %q", stderr.String())
	}
}

func TestRun_UnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer

	err := run([]string{"init"}, &stdout, &stderr)

	if err == nil {
		t.Fatal("run() error = nil, want error")
	}

	if !strings.Contains(err.Error(), "expected command") {
		t.Errorf("error = %v, want command error", err)
	}
}

func TestRun_MissingModule(t *testing.T) {
	var stdout, stderr bytes.Buffer
	target := filepath.Join(t.TempDir(), "shop")

	err := run([]string{"new", target}, &stdout, &stderr)

	if err == nil {
		t.Fatal("run() error = nil, want error")
	}

	if !strings.Contains(err.Error(), "module cannot be empty") {
		t.Errorf("error = %v, want module error", err)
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

	if !strings.Contains(err.Error(), "unknown template") {
		t.Errorf("error = %v, want template error", err)
	}
}

func TestRun_TargetNotEmpty(t *testing.T) {
	var stdout, stderr bytes.Buffer
	target := filepath.Join(t.TempDir(), "shop")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}

	if err := os.WriteFile(filepath.Join(target, "x.txt"), []byte("x"), 0o600); err != nil {
		t.Fatalf("setup: %v", err)
	}
	err := run([]string{"new", "-module", "github.com/x/shop", target}, &stdout, &stderr)

	if err == nil {
		t.Fatal("run() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "not empty") {
		t.Errorf("error = %v, want not-empty error", err)
	}
}
