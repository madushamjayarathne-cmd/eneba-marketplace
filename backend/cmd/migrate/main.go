package main

import (
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/config"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/platform"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/migrations"
)

const usage = `usage:
  migrate up
  migrate down [steps]   (default 1)
  migrate reset         (test databases only)
  migrate version`

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(os.Args[1:]); err != nil {
		logger.Error("migrate failed", "error", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("%s", usage)
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	switch args[0] {
	case "up":
		if err := platform.Migrate(cfg.DatabaseURL, migrations.FS); err != nil {
			return err
		}
		return printVersion(cfg.DatabaseURL)
	case "down":
		steps := 1
		if len(args) > 1 {
			steps, err = strconv.Atoi(args[1])
			if err != nil || steps < 1 {
				return fmt.Errorf("steps must be a positive integer")
			}
		}
		if err := platform.MigrateDownSteps(cfg.DatabaseURL, migrations.FS, steps); err != nil {
			return err
		}
		return printVersion(cfg.DatabaseURL)
	case "reset":
		return resetTestDatabase(cfg.DatabaseURL)
	case "version":
		return printVersion(cfg.DatabaseURL)
	default:
		return fmt.Errorf("%s", usage)
	}
}

// resetTestDatabase drops every table in the public schema. It refuses any database whose name
// does not end in _test, so development and production data cannot be wiped by this command.
func resetTestDatabase(databaseURL string) error {
	u, err := url.Parse(databaseURL)
	if err != nil {
		return fmt.Errorf("parse database url: %w", err)
	}
	name := strings.TrimPrefix(u.Path, "/")
	if !strings.HasSuffix(name, "_test") {
		return fmt.Errorf("refusing to reset database %q: name must end in _test", name)
	}
	db, err := platform.OpenDB(databaseURL)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	if _, err := sqlDB.Exec("DROP SCHEMA public CASCADE; CREATE SCHEMA public;"); err != nil {
		return fmt.Errorf("reset schema: %w", err)
	}
	fmt.Printf("reset database %s\n", name)
	return nil
}

func printVersion(databaseURL string) error {
	version, dirty, err := platform.MigrationVersion(databaseURL, migrations.FS)
	if err != nil {
		return err
	}
	fmt.Printf("version=%d dirty=%t\n", version, dirty)
	return nil
}
