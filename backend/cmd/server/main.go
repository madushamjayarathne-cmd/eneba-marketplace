package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/config"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/httpapi"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/platform"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/service"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/store"
)

const (
	shutdownTimeout = 10 * time.Second
	keyCheckTimeout = 5 * time.Second
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("server stopped with error", "error", err)
		os.Exit(1)
	}
}

// verifyKeyCipher fails startup when KEY_ENCRYPTION_KEY cannot decrypt stored keys, so a mismatched key never serves traffic.
func verifyKeyCipher(logger *slog.Logger, orderStore *store.OrderStore) error {
	ctx, cancel := context.WithTimeout(context.Background(), keyCheckTimeout)
	defer cancel()
	if err := orderStore.VerifyKeyCipher(ctx); err != nil {
		return err
	}
	logger.Info("digital key encryption verified")
	return nil
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	cipher, err := platform.NewKeyCipher(cfg.KeyEncryptionKey)
	if err != nil {
		return err
	}

	gormDB, err := platform.OpenDB(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() { _ = platform.CloseDB(gormDB) }()

	sqlDB, err := gormDB.DB()
	if err != nil {
		return err
	}

	secureCookies := cfg.AppEnv == config.EnvProduction

	catalogSvc := service.NewCatalogService(store.NewCatalogStore(gormDB))
	homepageSvc := service.NewHomepageService(store.NewHomepageStore(gormDB))
	authSvc := service.NewAuthService(
		store.NewUserStore(gormDB),
		platform.NewJWTIssuer(cfg.JWTSecret, service.SessionTTL),
	)
	checkoutSvc := service.NewCheckoutService(
		store.NewCheckoutStore(gormDB),
		platform.SimulatedPayments{},
	)
	orderStore := store.NewOrderStore(gormDB, cipher)
	if err := verifyKeyCipher(logger, orderStore); err != nil {
		return err
	}
	ordersSvc := service.NewOrdersService(orderStore)

	router := httpapi.NewRouter(httpapi.Deps{
		Logger:   logger,
		SQLDB:    sqlDB,
		Catalog:  httpapi.NewCatalogHandler(catalogSvc, logger),
		Homepage: httpapi.NewHomepageHandler(homepageSvc, logger),
		Auth:     httpapi.NewAuthHandler(authSvc, logger, secureCookies),
		Checkout: httpapi.NewCheckoutHandler(checkoutSvc, logger),
		Orders:   httpapi.NewOrdersHandler(ordersSvc, logger),
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", srv.Addr, "env", cfg.AppEnv)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
