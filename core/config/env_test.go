package config

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDuration(t *testing.T) {
	tests := []struct {
		name    string
		value   *string // nil = env tidak di-set
		want    time.Duration
		wantErr bool
	}{
		{"unset uses default", nil, 5 * time.Second, false},
		{"empty uses default", ptr(""), 5 * time.Second, false},
		{"valid", ptr("2m"), 2 * time.Minute, false},
		{"invalid", ptr("abc"), 0, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.value != nil {
				t.Setenv("TEST_DURATION", *tc.value)
			}

			got, err := Duration("TEST_DURATION", 5*time.Second)

			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), "TEST_DURATION") {
					t.Fatalf("Duration() error = %v, want error mentioning TEST_DURATION", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Duration() error = %v", err)
			}
			if got != tc.want {
				t.Errorf("Duration() = %v, want = %v", got, tc.want)
			}
		})
	}
}

func TestInt(t *testing.T) {
	tests := []struct {
		name    string
		value   *string // nil = env tidak di-set
		want    int
		wantErr bool
	}{
		{"unset uses default", nil, 42, false},
		{"empty uses default", ptr(""), 42, false},
		{"valid", ptr("43"), 43, false},
		{"invalid", ptr("abc"), 0, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.value != nil {
				t.Setenv("TEST_DURATION", *tc.value)
			}

			got, err := Int("TEST_DURATION", 42)

			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), "TEST_DURATION") {
					t.Fatalf("Duration() error = %v, want error mentioning TEST_DURATION", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Duration() error = %v", err)
			}
			if got != tc.want {
				t.Errorf("Duration() = %v, want = %v", got, tc.want)
			}
		})
	}
}

func TestList(t *testing.T) {
	def := []string{"default"}

	tests := []struct {
		name  string
		value *string // nil = env tidak di-set
		want  []string
	}{
		{"unset uses default", nil, def},
		{"empty gives empty list", ptr(""), []string{}},
		{"trims and drops empty items", ptr(" a, ,b "), []string{"a", "b"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.value != nil {
				t.Setenv("TEST_LIST", *tc.value)
			}

			got := List("TEST_LIST", def)

			if !slices.Equal(got, tc.want) {
				t.Errorf("List() = %q, want = %q", got, tc.want)
			}
		})
	}
}
func TestString(t *testing.T) {
	tests := []struct {
		name  string
		value *string // nil = env tidak di-set
		want  string
	}{
		{"unset uses default", nil, "default"},
		{"empty stays empty", ptr(""), ""}, // beda dengan Int/Duration: dipakai untuk cek nilai wajib
		{"set", ptr("x"), "x"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.value != nil {
				t.Setenv("TEST_STRING", *tc.value)
			}

			got := String("TEST_STRING", "default")

			if got != tc.want {
				t.Errorf("String() = %q, want = %q", got, tc.want)
			}
		})
	}
}

func ptr(s string) *string { return &s }
