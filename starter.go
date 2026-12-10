package gostarter

import "embed"

// Files berisi semua file yang disalin ke project baru.
// Daftar ini sengaja eksplisit: .env (berisi secret) TIDAK BOLEH ikut.
//
//go:embed core templates migrations
//go:embed Makefile Dockerfile compose.yaml go.mod go.sum LICENSE
//go:embed .env.example .golangci.yml .gitignore .dockerignore .gitattributes .github/workflows/ci.yml

var Files embed.FS
