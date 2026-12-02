// Package testutil provides a migrated, seeded PostgreSQL database for integration tests.
package testutil

import (
	"context"
	"fmt"
	neturl "net/url"
	"os"
	"sync"
	"testing"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/platform"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/seed"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/migrations"
	"gorm.io/gorm"
)

// setupLockKey serialises setup across test packages, which `go test ./...` runs in parallel.
const setupLockKey = 7317001

var (
	setupOnce sync.Once
	setupDB   *gorm.DB
	setupErr  error
)

// SeededDB returns a shared database with migrations applied and seed data loaded.
// Tests are skipped when TEST_DATABASE_URL is unset. Use a dedicated database such as eneba_test.
func SeededDB(t *testing.T) *gorm.DB {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping database test")
	}
	setupOnce.Do(func() {
		setupDB, setupErr = setup(url)
	})
	if setupErr != nil {
		t.Fatalf("test database setup: %v", setupErr)
	}
	return setupDB
}

// Fail closed before migrations, fixtures or the seeder can modify data.
func validateTestDatabaseURL(raw string) error {
	u, err := neturl.Parse(raw)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Path != "/eneba_test" {
		return fmt.Errorf("TEST_DATABASE_URL must be a PostgreSQL URL for eneba_test")
	}
	return nil
}

func setup(url string) (*gorm.DB, error) {
	if err := validateTestDatabaseURL(url); err != nil {
		return nil, err
	}
	db, err := platform.OpenDB(url)
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	var databaseName string
	if err := db.Raw("SELECT current_database()").Row().Scan(&databaseName); err != nil || databaseName != "eneba_test" {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("test connection must resolve to eneba_test")
	}
	conn, err := sqlDB.Conn(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, fmt.Sprintf("SELECT pg_advisory_lock(%d)", setupLockKey)); err != nil {
		return nil, err
	}
	defer func() { _, _ = conn.ExecContext(ctx, fmt.Sprintf("SELECT pg_advisory_unlock(%d)", setupLockKey)) }()

	if err := platform.Migrate(url, migrations.FS); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	cipher, err := platform.NewKeyCipher(TestKey())
	if err != nil {
		return nil, err
	}
	if err := seed.Run(ctx, db, cipher); err != nil {
		return nil, fmt.Errorf("seed: %w", err)
	}
	return db, nil
}

// TestKey is a fixed 32-byte key. It is never used outside tests.
func TestKey() []byte {
	return []byte("0123456789abcdef0123456789abcdef")
}

// Cipher returns the cipher that encrypted the seeded keys, so tests can decrypt them.
func Cipher(t *testing.T) *platform.KeyCipher {
	t.Helper()
	cipher, err := platform.NewKeyCipher(TestKey())
	if err != nil {
		t.Fatalf("test cipher: %v", err)
	}
	return cipher
}
