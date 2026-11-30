package main

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"github.com/madushajempower/eneba-marketplace/internal/config"
	"github.com/madushajempower/eneba-marketplace/internal/platform"
	"github.com/madushajempower/eneba-marketplace/migrations"
)

const usage = `usage:
  migrate up
  migrate down [steps]   (default 1)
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
	case "version":
		return printVersion(cfg.DatabaseURL)
	default:
		return fmt.Errorf("%s", usage)
	}
}

func printVersion(databaseURL string) error {
	version, dirty, err := platform.MigrationVersion(databaseURL, migrations.FS)
	if err != nil {
		return err
	}
	fmt.Printf("version=%d dirty=%t\n", version, dirty)
	return nil
}
