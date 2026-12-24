package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Duration membaca env key sebagai time.Duration ("30s", "24h").
// Kosong atau tidak di-set → defaultValue. Nilai tidak valid → error yang menyebut nama key.
func Duration(key string, defaultValue time.Duration) (time.Duration, error) {
	value, exists := os.LookupEnv(key)
	if !exists || value == "" {
		return defaultValue, nil
	}

	durationValue, err := time.ParseDuration(value)

	if err == nil {
		return durationValue, nil
	}

	return 0, fmt.Errorf("%s: invalid duration %q: %w", key, value, err)
}

// List membaca env key sebagai daftar yang dipisah koma, dengan spasi dan item kosong dibuang.
// Kalau key tidak di-set, hasilnya defaultValue.
func List(key string, defaultValue []string) []string {
	if value, exists := os.LookupEnv(key); exists {
		return splitAndTrim(value, ",")
	}
	return defaultValue
}

// Int membaca env key sebagai int. Kosong atau tidak di-set → defaultValue.
// Nilai tidak valid → error yang menyebut nama key.
func Int(key string, defaultValue int) (int, error) {
	value, exists := os.LookupEnv(key)
	if !exists || value == "" {
		return defaultValue, nil
	}

	intValue, err := strconv.Atoi(value)

	if err == nil {
		return intValue, nil
	}

	return 0, fmt.Errorf("%s: invalid integer %q: %w", key, value, err)
}

// String membaca env key. Kalau key tidak di-set, hasilnya defaultValue.
// Kalau di-set tapi kosong, hasilnya "" (dipakai untuk cek nilai wajib).
func String(key string, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
