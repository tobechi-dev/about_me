// Package config loads and validates the application configuration from the
// environment. Configuration is read once at startup and passed explicitly to
// the components that need it.
package config

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
)

// Environment describes the deployment environment.
type Environment string

const (
	EnvironmentDevelopment Environment = "development"
	EnvironmentProduction  Environment = "production"
)

const (
	defaultHost        = "0.0.0.0"
	defaultPort        = 8080
	defaultEnvironment = EnvironmentDevelopment
	defaultLogLevel    = slog.LevelInfo
)

// Config is the complete application configuration.
type Config struct {
	Host        string
	Port        int
	Environment Environment
	LogLevel    slog.Level
}

// Load reads configuration from the environment, applying documented defaults
// and returning an error for values that cannot be used safely.
func Load() (Config, error) {
	host := strings.TrimSpace(os.Getenv("HOST"))
	if host == "" {
		host = defaultHost
	}

	port, err := parsePort(os.Getenv("PORT"))
	if err != nil {
		return Config{}, err
	}

	environment, err := parseEnvironment(os.Getenv("APP_ENV"))
	if err != nil {
		return Config{}, err
	}

	logLevel, err := parseLogLevel(os.Getenv("LOG_LEVEL"))
	if err != nil {
		return Config{}, err
	}

	return Config{
		Host:        host,
		Port:        port,
		Environment: environment,
		LogLevel:    logLevel,
	}, nil
}

// Addr returns the TCP address the HTTP server should listen on.
func (c Config) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// IsProduction reports whether the application is running in production.
func (c Config) IsProduction() bool {
	return c.Environment == EnvironmentProduction
}

func parsePort(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultPort, nil
	}

	port, err := strconv.Atoi(raw)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("PORT must be an integer between 1 and 65535, got %q", raw)
	}
	return port, nil
}

func parseEnvironment(raw string) (Environment, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultEnvironment, nil
	}

	switch Environment(strings.ToLower(raw)) {
	case EnvironmentDevelopment:
		return EnvironmentDevelopment, nil
	case EnvironmentProduction:
		return EnvironmentProduction, nil
	default:
		return "", fmt.Errorf("APP_ENV must be %q or %q, got %q", EnvironmentDevelopment, EnvironmentProduction, raw)
	}
}

func parseLogLevel(raw string) (slog.Level, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultLogLevel, nil
	}

	switch strings.ToLower(raw) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("LOG_LEVEL must be one of debug, info, warn, error, got %q", raw)
	}
}
