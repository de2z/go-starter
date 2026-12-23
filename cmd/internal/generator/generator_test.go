package generator

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func testFS() fstest.MapFS {
	return fstest.MapFS{
		"go.mod":                                  {Data: []byte("module github.com/de2z/go-starter\n\ngo 1.27\n")},
		"templates/gin/cmd/api/main.go":           {Data: []byte("package main\n")},
		"templates/chi/cmd/api/main.go":           {Data: []byte("package main\n\nimport \"github.com/de2z/go-starter/templates/chi/internal/router\"\n")},
		"templates/chi/internal/router/router.go": {Data: []byte("package router\n")},
		"core/response/response.go":               {Data: []byte("package response\n")},
		"migrations/0001_init.sql":                {Data: []byte("-- +goose Up\n")},
	}

}
func TestGenerate_Chi(t *testing.T) {
	src := testFS()

	dir := filepath.Join(t.TempDir(), "shop")

	err := Generate(src, Options{Name: "shop", Module: "github.com/budi/shop", Template: "chi", Dir: dir})
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	mainSrc, err := os.ReadFile(filepath.Join(dir, "cmd", "api", "main.go"))
	if err != nil {
		t.Fatalf("read main.go: %v", err)
	}
	if !strings.Contains(string(mainSrc), `"github.com/budi/shop/internal/router"`) {
		t.Errorf("main.go imports not rewritten:\n%s", mainSrc)
	}

	for _, p := range []string{
		filepath.Join(dir, "internal", "router", "router.go"),
		filepath.Join(dir, "core", "response", "response.go"),
		filepath.Join(dir, "README.md"),
	} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("expected file %s: %v", p, err)
		}
	}

	if _, err := os.Stat(filepath.Join(dir, "templates")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("templates/ should not exist, stat err = %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "migrations", ".gitkeep")); err != nil {
		t.Errorf("migrations/.gitkeep should exist: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "migrations", "0001_init.sql")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("migrations/0001_init.sql should not exist, stat err = %v", err)
	}

	gomod, err := os.ReadFile(filepath.Join(dir, "go.mod"))

	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}

	if !strings.Contains(string(gomod), "module github.com/budi/shop") {
		t.Errorf("expcted got = %s, want = %s", string(gomod), "module github.com/budi/shop")
	}

}

func TestGenerate_InvalidCreatesNothing(t *testing.T) {

	src := testFS()

	dir := filepath.Join(t.TempDir(), "shop")

	err := Generate(src, Options{Name: "shop", Module: "github.com/budi/shop", Template: "chii", Dir: dir})
	if err == nil {
		t.Fatal("Generate() error = nil, want error")
	}

	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("dir %s should not be created, stat err = %v", dir, err)
	}
}
