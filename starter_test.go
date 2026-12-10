package gostarter

import (
	"io/fs"
	"testing"
)

func TestStarter_ExcludeSecrets(t *testing.T) {
	_, err := fs.Stat(Files, ".env")

	if err == nil {
		t.Errorf(".env must not be embedded")
	}
}

func TestStarter_HasTemplates(t *testing.T) {
	templates := []string{
		"templates/gin/cmd/api/main.go",
		"templates/chi/cmd/api/main.go",
		"core/config/config.go",
	}

	for _, template := range templates {
		if _, err := fs.Stat(Files, template); err != nil {
			t.Errorf("%s: %v", template, err)
		}
	}
}
