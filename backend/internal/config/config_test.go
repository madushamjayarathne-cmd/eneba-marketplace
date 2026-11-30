package config

import (
	"encoding/base64"
	"strings"
	"testing"
)

func lookupFrom(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) {
		v, ok := m[k]
		return v, ok
	}
}

func validEnv() map[string]string {
	return map[string]string{
		"APP_ENV":            "test",
		"DATABASE_URL":       "postgres://u:p@localhost:5432/db",
		"JWT_SECRET":         strings.Repeat("s", 32),
		"KEY_ENCRYPTION_KEY": base64.StdEncoding.EncodeToString(make([]byte, 32)),
	}
}

func TestLoadDefaultsPortAndAcceptsValidEnv(t *testing.T) {
	cfg, err := fromLookup(lookupFrom(validEnv()))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want 8080", cfg.Port)
	}
	if len(cfg.KeyEncryptionKey) != 32 {
		t.Errorf("key length = %d, want 32", len(cfg.KeyEncryptionKey))
	}
}

func TestLoadReportsAllProblemsTogether(t *testing.T) {
	_, err := fromLookup(lookupFrom(map[string]string{}))
	if err == nil {
		t.Fatal("expected error for empty environment")
	}
	for _, name := range []string{"APP_ENV", "DATABASE_URL", "JWT_SECRET", "KEY_ENCRYPTION_KEY"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error %q does not mention %s", err, name)
		}
	}
}

func TestLoadRejectsWrongKeyLength(t *testing.T) {
	env := validEnv()
	env["KEY_ENCRYPTION_KEY"] = base64.StdEncoding.EncodeToString(make([]byte, 16))
	if _, err := fromLookup(lookupFrom(env)); err == nil || !strings.Contains(err.Error(), "32 bytes") {
		t.Fatalf("expected 32-byte key error, got %v", err)
	}
}

func TestLoadRejectsShortJWTSecret(t *testing.T) {
	env := validEnv()
	env["JWT_SECRET"] = "too-short"
	if _, err := fromLookup(lookupFrom(env)); err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("expected JWT_SECRET error, got %v", err)
	}
}
