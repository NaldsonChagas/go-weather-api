package http

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(h *CityHandler) chi.Router {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", h.HealthCheck)

	r.Route("/cities", func(r chi.Router) {
		r.Post("/", h.CreateCity)
		r.Get("/", h.ListCities)
		r.Get("/{id}", h.GetCity)
		r.Put("/{id}", h.UpdateCity)
		r.Delete("/{id}", h.DeleteCity)
	})

	return r
}