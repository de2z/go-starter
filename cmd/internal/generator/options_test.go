package generator

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestValidate(t *testing.T) {
	src := fstest.MapFS{"templates/gin/cmd/api/main.go": {Data: []byte("package main")}}
	valid := Options{
		Name:     "shop",
		Module:   "github.com/x/shop",
		Template: "gin",
	}

	tests := []struct {
		name    string
		opts    Options
		wantErr bool
	}{
		{"valid", valid, false},
		{"uppercase name", Options{Name: "Shop", Module: valid.Module, Template: "gin"}, true},
		{"empty module", Options{Name: valid.Name, Module: "", Template: "gin"}, true},
		{"template chii", Options{Name: valid.Name, Module: valid.Module, Template: "chii"}, true},
		{"name start with digit", Options{Name: "1shop", Module: valid.Module, Template: "gin"}, true},
		{"empty name", Options{Name: "", Module: valid.Module, Template: "gin"}, true},
		{"module with space", Options{Name: valid.Name, Module: "github.com/x/my shop", Template: "gin"}, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.opts.Validate(src)
			if (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestCheckTarget_NotExists(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new")

	if err := checkTarget(dir); err != nil {
		t.Errorf("Check Target error = %v", err)
	}
}

func TestCheckTarget_Empty(t *testing.T) {
	dir := t.TempDir()

	if err := checkTarget(dir); err != nil {
		t.Errorf("Check Target error = %v", err)
	}
}

func TestCheckTarget_NotEmpty(t *testing.T) {
	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "x.txt"), []byte("x"), 0o600); err != nil {
		t.Fatalf("setup: %v", err)
	}

	if err := checkTarget(dir); err == nil {
		t.Error("Check Target was nill want error")
	}
}

func TestDBName(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"shop", "shop"},
		{"my-shop", "my_shop"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			opts := Options{Name: tc.name}
			if tc.want != opts.dbName() {
				t.Errorf("got = %s, want = %s", opts.dbName(), tc.want)
			}
		})
	}
}
