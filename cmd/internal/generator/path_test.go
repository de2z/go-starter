package generator

import "testing"

func TestTargetPath(t *testing.T) {
	tests := []struct {
		src     string
		tmpl    string
		wantDst string
		wantOK  bool
	}{
		{"templates/chi/cmd/api/main.go", "chi", "cmd/api/main.go", true},
		{"templates/chi/internal/router/router.go", "chi", "internal/router/router.go", true},
		{"templates/gin/cmd/api/main.go", "chi", "", false},
		{"core/config/config.go", "chi", "core/config/config.go", true},
		{"go.mod", "gin", "go.mod", true},
		{".github/workflows/ci.yml", "gin", ".github/workflows/ci.yml", true},
		{"templates/chimera/x.go", "chi", "", false},
		{"migrations/20261208065759_init.sql", "gin", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.src, func(t *testing.T) {
			dst, ok := targetPath(tc.src, tc.tmpl)
			if dst != tc.wantDst || ok != tc.wantOK {
				t.Errorf("targetPath(%q, %q) = (%q, %v), want (%q, %v)", tc.src, tc.tmpl, dst, ok, tc.wantDst, tc.wantOK)
			}
		})
	}
}
