package generator

import (
	"io/fs"
	"strings"
	"testing"

	gostarter "github.com/de2z/go-starter"
)

func TestBuildFixups_MatchRealFiles(t *testing.T) {
	for _, f := range buildFixups(Options{Name: "shop"}) {
		data, err := fs.ReadFile(gostarter.Files, f.file)
		if err != nil {
			t.Fatalf("read %s: %v", f.file, err)
		}
		if !strings.Contains(string(data), f.old) {
			t.Errorf("%s: fixup text not found (starter file changed?): %q", f.file, f.old)
		}
	}
}

func TestBuildFixups_NoTemplateLeft(t *testing.T) {
	fixups := buildFixups(Options{Name: "shop"})
	for _, file := range []string{"Makefile", "Dockerfile", "compose.yaml"} {
		data, err := fs.ReadFile(gostarter.Files, file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		got, err := applyFixups(file, string(data), fixups)
		if err != nil {
			t.Fatalf("applyFixups(%s): %v", file, err)
		}

		for _, word := range []string{"templates/", "TEMPLATE", "check-template"} {
			if strings.Contains(got, word) {
				t.Errorf("%s still contains %q after fixups:\n%s", file, word, got)
			}
		}
	}
}

func TestApplyFixups(t *testing.T) {
	fx := []fixup{{"Makefile", "A\n", ""}}

	got, err := applyFixups("Makefile", "A\nB\n", fx)
	if err != nil || got != "B\n" {
		t.Errorf("match: got (%q, %v), want (\"B\\n\", nil)", got, err)
	}

	got, err = applyFixups("Dockerfile", "A\n", fx)
	if err != nil || got != "A\n" {
		t.Errorf("other file: got (%q, %v), want (\"A\\n\", nil)", got, err)
	}

	if _, err = applyFixups("Makefile", "X\n", fx); err == nil {
		t.Error("not found: error = nil, want error")
	}

}

func TestBuildFixups_NoStarterNameLeft(t *testing.T) {
	fixups := buildFixups(Options{Name: "my-shop"})

	for _, file := range []string{".env.example", "core/config/config.go", ".github/workflows/ci.yml"} {
		data, err := fs.ReadFile(gostarter.Files, file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		got, err := applyFixups(file, string(data), fixups)
		if err != nil {
			t.Fatalf("applyFixups(%s): %v", file, err)
		}

		for _, word := range []string{"go-starter", "go_starter"} {
			if strings.Contains(got, word) {
				t.Errorf("%s still contains %q after fixups:\n%s", file, word, got)
			}
		}

		if file == ".env.example" && !strings.Contains(got, "DB_NAME=my_shop") {
			t.Errorf(".env.example missing DB_NAME=my_shop:\n%s", got)
		}
	}
}
