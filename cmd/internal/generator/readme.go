package generator

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"text/template"
)

//go:embed readme.md.tmpl
var readmeTmpl string

var readme = template.Must(template.New("readme").Parse(readmeTmpl))

func writeReadme(dir string, opts Options) error {
	f, err := os.Create(filepath.Join(dir, "README.md"))

	if err != nil {
		return fmt.Errorf("create README: %w", err)
	}

	if err := readme.Execute(f, opts); err != nil {
		_ = f.Close()
		return fmt.Errorf("render README: %w", err)
	}

	return f.Close()
}
