package generator

import "testing"

func TestRewriteImports(t *testing.T) {
	in := `import (
        "github.com/de2z/go-starter/core/config"
        "github.com/de2z/go-starter/templates/chi/internal/router"
	)`

	want := `import (
        "github.com/budi/shop/core/config"
        "github.com/budi/shop/internal/router"
	)`

	got := rewriteImports(in, "chi", "github.com/budi/shop")

	if got != want {
		t.Errorf("rewriteImports() =\n%s\nwant\n%s", got, want)
	}
}

func TestRewriteGoMod(t *testing.T) {
	in := "module github.com/de2z/go-starter\n\ngo 1.27\n"
	want := "module github.com/budi/shop\n\ngo 1.27\n"

	got := rewriteGoMod(in, "github.com/budi/shop")

	if got != want {
		t.Errorf("rewriteGoMod() =\n%s\nwant\n%s", got, want)
	}
}
