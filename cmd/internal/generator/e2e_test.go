package generator

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	gostarter "github.com/de2z/go-starter"
)

func runGo(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	out, err := cmd.CombinedOutput()

	if err != nil {
		t.Fatalf("go %s in %s: %v\n%s", strings.Join(args, " "), dir, err, out)
	}
}

func TestGenerate_RealProjectBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping end-to-end build in short mode")
	}

	for _, tmpl := range []string{"gin", "chi"} {
		t.Run(tmpl, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "my-shop")
			err := Generate(gostarter.Files, Options{Name: "my-shop", Module: "example.com/shop", Template: tmpl, Dir: dir})

			if err != nil {
				t.Fatalf("error = %v", err)
			}

			runGo(t, dir, "build", "./...")

			runGo(t, dir, "vet", "./...")
		})
	}
}
