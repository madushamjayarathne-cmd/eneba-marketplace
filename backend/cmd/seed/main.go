package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/config"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/platform"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/seed"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(); err != nil {
		logger.Error("seed failed", "error", err)
		os.Exit(1)
	}
	fmt.Println("seed complete")
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	cipher, err := platform.NewKeyCipher(cfg.KeyEncryptionKey)
	if err != nil {
		return err
	}
	db, err := platform.OpenDB(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() { _ = platform.CloseDB(db) }()

	return seed.Run(context.Background(), db, cipher)
}
