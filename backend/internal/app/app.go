package app

import (
	"context"
	"log/slog"
	"net/http"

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
	store, err := postgres.New(ctx, cfg.DatabaseURL)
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
