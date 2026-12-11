package generator

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func Generate(src fs.FS, opts Options) error {
	if err := opts.Validate(src); err != nil {
		return err
	}

	if err := checkTarget(opts.Dir); err != nil {
		return err
	}

	return fs.WalkDir(src, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		dst, ok := targetPath(path, opts.Template)
		if !ok {
			return nil
		}

		data, err := fs.ReadFile(src, path)
		if err != nil {
			return fmt.Errorf("read: %s: %w", path, err)
		}

		if filepath.Ext(path) == ".go" {
			data = []byte(rewriteImports(string(data), opts.Template, opts.Module))
		} else if path == "go.mod" {
			data = []byte(rewriteGoMod(string(data), opts.Module))
		}

		out := filepath.Join(opts.Dir, filepath.FromSlash(dst))

		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return fmt.Errorf("create dir for %s: %w", dst, err)
		}

		if err := os.WriteFile(out, data, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", dst, err)
		}

		return nil
	})
}
