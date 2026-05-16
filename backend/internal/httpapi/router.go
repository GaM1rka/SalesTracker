package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"salestracker/backend/internal/service"
)

func NewRouter(sales *service.Sales, logger *slog.Logger) http.Handler {
	api := &API{sales: sales, logger: logger}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(cors)

	r.Get("/health", api.health)
	r.Post("/items", api.createItem)
	r.Get("/items", api.listItems)
	r.Get("/items.csv", api.exportItemsCSV)
	r.Get("/items/{id}", api.getItem)
	r.Put("/items/{id}", api.updateItem)
	r.Delete("/items/{id}", api.deleteItem)
	r.Get("/analytics", api.analytics)

	return r
}
