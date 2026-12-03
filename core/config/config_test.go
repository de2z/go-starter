package config

import (
	"strings"
	"testing"
)

func TestLoad_InvalidPort(t *testing.T) {

	t.Setenv("HTTP_PORT", "abc")

	_, err := Load()

	if err == nil {
		t.Fatal("Expected error for invalid HTTP_PORT, got nil")
	}

	if !strings.Contains(err.Error(), "invalidHTTP_PORT") {
		t.Fatalf("Expected error message to contain 'invalid HTTP_PORT', got: %v", err)
	}
}

func TestLoad_ValidPort(t *testing.T) {

	t.Setenv("HTTP_PORT", "8080")

	_, err := Load()

	if err != nil {
		t.Fatalf("Expected no error for valid HTTP_PORT, got: %v", err)
	}
}

func TestLoad_InvalidEnv(t *testing.T) {
	t.Setenv("APP_ENV", "prod")

	_, err := Load()
	if err == nil {
		t.Fatal("Expected error for invalid APP_ENV, got nil")
	}
}
