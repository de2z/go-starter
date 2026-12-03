package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	App      AppConfig
	HTTP     HTTPConfig
	Shutdown ShutdownConfig
}

type AppConfig struct {
	Name string
	Env  string
}

type HTTPConfig struct {
	Port              string
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	ReadHeaderTimeout time.Duration
	IdleTimeout       time.Duration
	MaxHeaderBytes    int
	TrustedProxies    []string
}

type ShutdownConfig struct {
	Period     time.Duration
	HardPeriod time.Duration
	DrainDelay time.Duration
}

func Load() (*Config, error) {

	errLoad := godotenv.Load()

	if errLoad != nil {
		if !errors.Is(errLoad, os.ErrNotExist) {
			return nil, fmt.Errorf("failed to load .env file: %w", errLoad)
		}
	}

	var errs []error
	cfg := &Config{}

	cfg.App.Name = getString("APP_NAME", "go-starter")
	cfg.App.Env = getString("APP_ENV", "development")

	var err error

	if err = validPort("HTTP_PORT", getString("HTTP_PORT", "8080")); err != nil {
		errs = append(errs, err)
	}

	if err = validEnv("APP_ENV", cfg.App.Env); err != nil {
		errs = append(errs, err)
	}

	cfg.HTTP.Port = getString("HTTP_PORT", "8080")

	cfg.HTTP.ReadTimeout, err = getDuration("HTTP_READ_TIMEOUT", 10*time.Second)

	if err != nil {
		errs = append(errs, err)
	}

	cfg.HTTP.WriteTimeout, err = getDuration("HTTP_WRITE_TIMEOUT", 10*time.Second)

	if err != nil {
		errs = append(errs, err)
	}

	cfg.HTTP.ReadHeaderTimeout, err = getDuration("HTTP_READ_HEADER_TIMEOUT", 10*time.Second)

	if err != nil {
		errs = append(errs, err)
	}

	cfg.HTTP.IdleTimeout, err = getDuration("HTTP_IDLE_TIMEOUT", 60*time.Second)

	if err != nil {
		errs = append(errs, err)
	}

	cfg.HTTP.MaxHeaderBytes, err = getInt("HTTP_MAX_HEADER_BYTES", 1<<20)
	if err != nil {
		errs = append(errs, err)
	}
	cfg.HTTP.TrustedProxies = getList("HTTP_TRUSTED_PROXIES", []string{})

	cfg.Shutdown.Period, err = getDuration("SHUTDOWN_TIMEOUT", 15*time.Second)

	if err != nil {
		errs = append(errs, err)
	}

	cfg.Shutdown.HardPeriod, err = getDuration("SHUTDOWN_HARD_PERIOD", 5*time.Second)

	if err != nil {
		errs = append(errs, err)
	}

	cfg.Shutdown.DrainDelay, err = getDuration("SHUTDOWN_DRAIN_DELAY", 0*time.Second)

	if err != nil {
		errs = append(errs, err)
	}

	if err := errors.Join(errs...); err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	return cfg, nil
}

func getString(key string, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getInt(key string, defaultValue int) (int, error) {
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

func getList(key string, defaultValue []string) []string {
	if value, exists := os.LookupEnv(key); exists {
		return splitAndTrim(value, ",")
	}
	return defaultValue
}

func splitAndTrim(s string, sep string) []string {
	ret := []string{}
	for _, part := range strings.Split(s, sep) {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			ret = append(ret, trimmed)
		}
	}
	return ret
}

func getDuration(key string, defaultValue time.Duration) (time.Duration, error) {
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

func validPort(key, port string) error {
	n, err := strconv.Atoi(port)

	if err != nil {
		return fmt.Errorf("%s: invalid port %q: %w", key, port, err)
	}
	if n < 1 || n > 65535 {
		return fmt.Errorf("%s: port %d out of range (1-65535)", key, n)
	}
	return nil
}

func validEnv(key, env string) error {
	validEnvs := []string{"development", "staging", "production"}
	for _, validEnv := range validEnvs {
		if env == validEnv {
			return nil
		}
	}
	return fmt.Errorf("%s: invalid environment %q: must be one of %v", key, env, validEnvs)
}
