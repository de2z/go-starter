package config

import (
	"log/slog"
	"strings"
	"testing"
)

func TestLoad_InvalidPort(t *testing.T) {

	t.Setenv("HTTP_PORT", "abc")

	_, err := Load()

	if err == nil {
		t.Fatal("Expected error for invalid HTTP_PORT, got nil")
	}

	if !strings.Contains(err.Error(), "HTTP_PORT") {
		t.Fatalf("Expected error message to contain 'invalid HTTP_PORT', got: %v", err)
	}
}

func TestLoad_LimitedPortRange(t *testing.T) {

	t.Setenv("HTTP_PORT", "70000")

	_, err := Load()

	if err == nil {
		t.Fatal("Expected error for port 70000, got nil")
	}

	if !strings.Contains(err.Error(), "HTTP_PORT") {
		t.Fatalf("Expected error message to contain 'invalid HTTP_PORT', got: %v", err)
	}
}

func TestLoad_ValidPort(t *testing.T) {

	t.Setenv("HTTP_PORT", "8080")

	cfg, err := Load()

	if err != nil {
		t.Fatalf("Expected no error for valid HTTP_PORT, got: %v", err)
	}

	if cfg.HTTP.Port != "8080" {
		t.Error("Expected port is 8080")
	}
}

func TestLoad_InvalidEnv(t *testing.T) {
	t.Setenv("APP_ENV", "prod")

	_, err := Load()
	if err == nil {
		t.Fatal("Expected error for invalid APP_ENV, got nil")
	}

	if !strings.Contains(err.Error(), "APP_ENV") {
		t.Fatalf("Expected error message to contain 'invalid APP_ENV', got: %v", err)
	}
}

func TestLoad_InvalidLogLevel(t *testing.T) {
	t.Setenv("LOG_LEVEL", "invalid")

	_, err := Load()
	if err == nil {
		t.Fatal("Expected error for invalid LOG_LEVEL, got nil")
	}

	if !strings.Contains(err.Error(), "LOG_LEVEL") {
		t.Fatalf("Expected error message to contain 'invalid LOG_LEVEL', got: %v", err)
	}
}

func TestLoad_InvalidLogFormat(t *testing.T) {
	t.Setenv("LOG_FORMAT", "invalid")
	_, err := Load()
	if err == nil {
		t.Fatal("Expected error for invalid LOG_FORMAT, got nil")
	}

	if !strings.Contains(err.Error(), "LOG_FORMAT") {
		t.Fatalf("Expected error message to contain 'invalid LOG_FORMAT', got: %v", err)
	}
}

func TestLoad_ValidLogLevel(t *testing.T) {
	t.Setenv("LOG_LEVEL", "debug")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Expected no error for valid LOG_LEVEL, got: %v", err)
	}

	if cfg.Log.Level != slog.LevelDebug {
		t.Fatalf("Level = %v, want DEBUG", cfg.Log.Level)
	}
}

func TestLoad_ValidLogFormat(t *testing.T) {
	t.Setenv("LOG_FORMAT", "text")
	cfg, err := Load()

	if err != nil {
		t.Fatalf("Expected no error for valid LOG_FORMAT, got: %v", err)
	}

	if cfg.Log.Format != "text" {
		t.Fatalf("Invalid format level got: %s", cfg.Log.Format)
	}
}
