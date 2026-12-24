package config

import (
	"errors"
	"fmt"
	"log/slog"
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
	Log      LogConfig
	DB       DBConfig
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

type LogConfig struct {
	Level  slog.Level
	Format string
}

type DBConfig struct {
	Name           string
	Host           string
	Username       string
	Password       string
	Port           string
	SSLMode        string
	MaxConns       int
	ConnectTimeout time.Duration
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

	cfg.App.Name = String("APP_NAME", "go-starter")
	cfg.App.Env = String("APP_ENV", "development")

	var err error

	cfg.HTTP.Port = String("HTTP_PORT", "8080")

	if err = validPort("HTTP_PORT", cfg.HTTP.Port); err != nil {
		errs = append(errs, err)
	}

	if err = validEnv("APP_ENV", cfg.App.Env); err != nil {
		errs = append(errs, err)
	}

	cfg.HTTP.ReadTimeout, err = Duration("HTTP_READ_TIMEOUT", 10*time.Second)

	if err != nil {
		errs = append(errs, err)
	}

	cfg.HTTP.WriteTimeout, err = Duration("HTTP_WRITE_TIMEOUT", 10*time.Second)

	if err != nil {
		errs = append(errs, err)
	}

	cfg.HTTP.ReadHeaderTimeout, err = Duration("HTTP_READ_HEADER_TIMEOUT", 10*time.Second)

	if err != nil {
		errs = append(errs, err)
	}

	cfg.HTTP.IdleTimeout, err = Duration("HTTP_IDLE_TIMEOUT", 60*time.Second)

	if err != nil {
		errs = append(errs, err)
	}

	cfg.HTTP.MaxHeaderBytes, err = Int("HTTP_MAX_HEADER_BYTES", 1<<20)
	if err != nil {
		errs = append(errs, err)
	}
	cfg.HTTP.TrustedProxies = List("HTTP_TRUSTED_PROXIES", []string{})

	cfg.Shutdown.Period, err = Duration("SHUTDOWN_TIMEOUT", 15*time.Second)

	if err != nil {
		errs = append(errs, err)
	}

	cfg.Shutdown.HardPeriod, err = Duration("SHUTDOWN_HARD_PERIOD", 5*time.Second)

	if err != nil {
		errs = append(errs, err)
	}

	cfg.Shutdown.DrainDelay, err = Duration("SHUTDOWN_DRAIN_DELAY", 0*time.Second)

	if err != nil {
		errs = append(errs, err)
	}

	levelLog, err := getLogLevel("LOG_LEVEL", slog.LevelInfo)

	if err != nil {
		errs = append(errs, err)
	}

	cfg.Log.Level = levelLog

	cfg.Log.Format = String("LOG_FORMAT", "json")

	if err = validLogFormat("LOG_FORMAT", cfg.Log.Format); err != nil {
		errs = append(errs, err)
	}

	cfg.DB.Host = String("DB_HOST", "localhost")
	cfg.DB.Name = String("DB_NAME", "go_starter")
	cfg.DB.Port = String("DB_PORT", "5432")

	if err := validPort("DB_PORT", cfg.DB.Port); err != nil {
		errs = append(errs, err)
	}

	cfg.DB.Username = String("DB_USERNAME", "")
	if cfg.DB.Username == "" {
		errs = append(errs, errors.New("DB_USERNAME is required"))
	}

	cfg.DB.Password = String("DB_PASSWORD", "")
	if cfg.DB.Password == "" {
		errs = append(errs, errors.New("DB_PASSWORD is required"))
	}

	cfg.DB.SSLMode = String("DB_SSLMODE", "require")
	mapSslMode := map[string]bool{
		"require":     true,
		"disable":     true,
		"verify-ca":   true,
		"verify-full": true,
	}

	if !mapSslMode[cfg.DB.SSLMode] {
		errs = append(errs, fmt.Errorf("DB_SSLMODE must be one of disable, require, verify-ca, verify-full, got %q", cfg.DB.SSLMode))
	}

	cfg.DB.MaxConns, err = Int("DB_MAX_CONNS", 10)

	if err != nil {
		errs = append(errs, err)
	}

	if cfg.DB.MaxConns < 1 {
		errs = append(errs, fmt.Errorf("DB_MAX_CONNS must be >= 1, got %d", cfg.DB.MaxConns))
	}

	cfg.DB.ConnectTimeout, err = Duration("DB_CONNECT_TIMEOUT", 5*time.Second)

	if err != nil {
		errs = append(errs, err)
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return cfg, nil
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

func getLogLevel(key string, def slog.Level) (slog.Level, error) {
	var lvl slog.Level
	level, exists := os.LookupEnv(key)

	if !exists || level == "" {
		return def, nil
	}

	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		return 0, fmt.Errorf("%s: invalid log level %q: %w", key, level, err)
	}
	return lvl, nil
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

func validLogFormat(key, format string) error {
	validFormats := []string{"text", "json"}
	for _, validFormat := range validFormats {
		if format == validFormat {
			return nil
		}
	}
	return fmt.Errorf("%s: invalid log format %q: must be one of %v", key, format, validFormats)
}
