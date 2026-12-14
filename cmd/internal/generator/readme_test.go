package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteReadme(t *testing.T) {
	dir := t.TempDir()
	opts := Options{Name: "my-shop", Module: "github.com/budi/my-shop", Template: "chi"}

	if err := writeReadme(dir, opts); err != nil {
		t.Fatalf("writeReadme() error = %v", err)
	}

	got, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatalf("read README: %v", err)
	}

	if !strings.Contains(string(got), `# my-shop`) {
		t.Errorf("got = %s, want = %s", got, `# my-shop`)
	}
	if !strings.Contains(string(got), "chi template") {
		t.Errorf("got = %s, want = %s", got, "chi template")
	}

	if strings.Contains(string(got), `{{`) {
		t.Error("still contain {{")
	}
}
