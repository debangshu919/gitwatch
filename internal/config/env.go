// Package config loads shared process environment for GitWatch services.
package config

import (
	"os"
	"strings"
)

// EnvVars holds process-wide runtime settings shared by every service.
type EnvVars struct {
	Env       string
	LogLevel  string
	LogFormat string
}

// Load reads shared environment variables. Missing values fall back to local defaults.
func Load() EnvVars {
	return EnvVars{
		Env:       getenv("ENV", "dev"),
		LogLevel:  getenv("LOG_LEVEL", "info"),
		LogFormat: getenv("LOG_FORMAT", defaultLogFormat()),
	}
}

func defaultLogFormat() string {
	if strings.EqualFold(os.Getenv("ENV"), "production") || strings.EqualFold(os.Getenv("ENV"), "prod") {
		return "json"
	}
	return "text"
}

func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// Get returns an environment variable or fallback when unset.
func Get(key, fallback string) string {
	return getenv(key, fallback)
}
