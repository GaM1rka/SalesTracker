package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"salestracker/backend/internal/config"
	"salestracker/backend/internal/httpapi"
	"salestracker/backend/internal/migrations"
	"salestracker/backend/internal/service"
	"salestracker/backend/internal/storage/postgres"
)

type App struct {
	store  *postgres.Store
	router http.Handler
}

func New(ctx context.Context, cfg config.Config, logger *slog.Logger) (*App, error) {
	store, err := connectPostgres(ctx, cfg.DatabaseURL, logger)
	if err != nil {
		return nil, err
	}

	if err := migrations.Run(ctx, store.Pool(), cfg.MigrationsDir); err != nil {
		store.Close()
		return nil, err
	}

	sales := service.NewSales(store)
	return &App{
		store:  store,
		router: httpapi.NewRouter(sales, logger),
	}, nil
}

func (a *App) Handler() http.Handler {
	return a.router
}

func (a *App) Close() {
	a.store.Close()
}

func connectPostgres(ctx context.Context, databaseURL string, logger *slog.Logger) (*postgres.Store, error) {
	const attempts = 20

	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		store, err := postgres.New(ctx, databaseURL)
		if err == nil {
			return store, nil
		}

		lastErr = err
		logger.Warn("postgres connection failed, retrying", "attempt", attempt, "max_attempts", attempts, "error", err)

		timer := time.NewTimer(time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}

	return nil, fmt.Errorf("connect postgres after %d attempts: %w", attempts, lastErr)
}
