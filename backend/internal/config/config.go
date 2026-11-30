// Package config loads runtime configuration from environment variables.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
)

const (
	EnvDevelopment = "development"
	EnvTest        = "test"
	EnvProduction  = "production"
)

type Config struct {
	AppEnv           string
	Port             string
	DatabaseURL      string
	JWTSecret        string
	KeyEncryptionKey []byte
}

// Load reads configuration from the process environment and reports every problem at once.
func Load() (Config, error) {
	return fromLookup(os.LookupEnv)
}

func fromLookup(lookup func(string) (string, bool)) (Config, error) {
	get := func(name string) string {
		v, _ := lookup(name)
		return strings.TrimSpace(v)
	}

	var problems []string
	cfg := Config{
		AppEnv:      get("APP_ENV"),
		Port:        get("PORT"),
		DatabaseURL: get("DATABASE_URL"),
		JWTSecret:   get("JWT_SECRET"),
	}

	if cfg.AppEnv == "" {
		problems = append(problems, "APP_ENV is required (development|test|production)")
	} else if cfg.AppEnv != EnvDevelopment && cfg.AppEnv != EnvTest && cfg.AppEnv != EnvProduction {
		problems = append(problems, fmt.Sprintf("APP_ENV must be development, test or production, got %q", cfg.AppEnv))
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.DatabaseURL == "" {
		problems = append(problems, "DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		problems = append(problems, "JWT_SECRET is required")
	} else if len(cfg.JWTSecret) < 32 {
		problems = append(problems, "JWT_SECRET must be at least 32 characters")
	}

	keyB64 := get("KEY_ENCRYPTION_KEY")
	if keyB64 == "" {
		problems = append(problems, "KEY_ENCRYPTION_KEY is required (base64 of 32 bytes)")
	} else if key, err := base64.StdEncoding.DecodeString(keyB64); err != nil {
		problems = append(problems, "KEY_ENCRYPTION_KEY must be valid base64")
	} else if len(key) != 32 {
		problems = append(problems, fmt.Sprintf("KEY_ENCRYPTION_KEY must decode to 32 bytes, got %d", len(key)))
	} else {
		cfg.KeyEncryptionKey = key
	}

	if len(problems) > 0 {
		return Config{}, errors.New("invalid configuration: " + strings.Join(problems, "; "))
	}
	return cfg, nil
}
