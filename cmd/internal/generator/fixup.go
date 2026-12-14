package generator

import (
	"fmt"
	"strings"
)

type fixup struct {
	file string
	old  string
	new  string
}

func buildFixups(opts Options) []fixup {
	return []fixup{
		{"Makefile", "TEMPLATE ?= gin\n", ""},
		{"Makefile", "APP := ./templates/$(TEMPLATE)/cmd/api", "APP := ./cmd/api"},
		{"Makefile", "run: check-template", "run:"},
		{"Makefile", "build: check-template", "build:"},
		{"Makefile", ".PHONY: check-template", ".PHONY:"},
		{"Makefile", "docker build --build-arg TEMPLATE=$(TEMPLATE) -t go-starter:$(TEMPLATE) .", "docker build -t " + opts.Name + ":dev ."},
		{"Dockerfile", "ARG TEMPLATE=gin\n\n", ""},
		{"Makefile", "check-template:\n\t@test -d ./templates/$(TEMPLATE)/cmd/api || (echo \"unknown TEMPLATE=$(TEMPLATE) (gin|chi)\"; exit 1)\n\n", ""},
		{"Dockerfile", "./templates/${TEMPLATE}/cmd/api", "./cmd/api"},
		{"compose.yaml", `    build:
      context: .
      args:
        TEMPLATE: ${TEMPLATE:-gin}
`, "    build: .\n"},
		{".env.example", "APP_NAME=go-starter", "APP_NAME=" + opts.Name},
		{"core/config/config.go", `getString("APP_NAME", "go-starter")`, `getString("APP_NAME", "` + opts.Name + `")`},
		{".env.example", "DB_NAME=go_starter", "DB_NAME=" + opts.dbName()},
		{"core/config/config.go", `getString("DB_NAME", "go_starter")`, `getString("DB_NAME", "` + opts.dbName() + `")`},
		{".github/workflows/ci.yml", `POSTGRES_DB: go_starter`, `POSTGRES_DB: ` + opts.dbName()},
		{".github/workflows/ci.yml", `DB_NAME: go_starter`, `DB_NAME: ` + opts.dbName()},
		{".github/workflows/ci.yml", "-d go_starter", "-d " + opts.dbName()},
		{".github/workflows/ci.yml", `GOOSE_DBSTRING: host=localhost port=5432 user=app password=app dbname=go_starter sslmode=disable`, `GOOSE_DBSTRING: host=localhost port=5432 user=app password=app dbname=` + opts.dbName() + ` sslmode=disable`},
	}
}

func applyFixups(p, content string, fixups []fixup) (string, error) {
	for _, f := range fixups {
		if f.file != p {
			continue
		}
		if !strings.Contains(content, f.old) {
			return "", fmt.Errorf("fixup %s: text not found: %q", p, f.old)
		}
		content = strings.Replace(content, f.old, f.new, 1)
	}
	return content, nil
}
