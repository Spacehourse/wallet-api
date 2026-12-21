// @title Wallet API
// @version 1.0
// @description REST API для управления личными финансами
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpAdapter "github.com/spacehourse/wallet-api/internal/adapter/http"
	"github.com/spacehourse/wallet-api/internal/adapter/postgres"
	"github.com/spacehourse/wallet-api/internal/config"
	"github.com/spacehourse/wallet-api/internal/usecase"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// Настраиваем логгер
	var logHandler slog.Handler // Используем интерфейс, а не конкретный тип!

	if cfg.App.Env == "prod" {
		logHandler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	} else {
		logHandler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	}

	logger := slog.New(logHandler)
	slog.SetDefault(logger)

	logger.Info("starting wallet-api",
		"port", cfg.App.Port,
		"env", cfg.App.Env,
	)

	// Подключаемся к PostgreSQL
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, cfg.PG.DSN())
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}
	defer pool.Close()

	// Создаём репозитории
	userRepo := postgres.NewUserRepository(pool)
	walletRepo := postgres.NewWalletRepository(pool)
	txRepo := postgres.NewTransactionRepository(pool)
	categoryRepo := postgres.NewCategoryRepository(pool)
	txManager := postgres.NewTransactionManager(pool)

	logger.Info("repositories initialized")

	// Создаём use-case
	authUC := usecase.NewAuthUseCase(userRepo, cfg.JWT)
	walletUC := usecase.NewWalletUseCase(walletRepo, userRepo)
	txUC := usecase.NewTransactionUseCase(txRepo, walletRepo, txManager)
	categoryUC := usecase.NewCategoryUseCase(categoryRepo)

	logger.Info("use cases initialized")

	// Создаём роутер
	router := httpAdapter.NewRouter(authUC, walletUC, txUC, categoryUC)

	srv := &http.Server{
		Addr:         ":" + cfg.App.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("http server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutdown signal received, draining connections...")
	case err := <-errCh:
		logger.Error("server error", "error", err)
		return err
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		return err
	}

	logger.Info("server stopped gracefully")
	return nil
}
