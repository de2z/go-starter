package generator

import (
	"fmt"
	"os"
	"path/filepath"
)

func writeEmptyMigrations(dir string) error {
	migDir := filepath.Join(dir, "migrations")
	if err := os.MkdirAll(migDir, 0o775); err != nil {
		return fmt.Errorf("create migration dir: %w", err)
	}

	if err := os.WriteFile(filepath.Join(migDir, ".gitkeep"), nil, 0o644); err != nil {
		return fmt.Errorf("write migrations/.gitkeep: %w", err)
	}

	return nil
}
