package http

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/naldsonChagas/go-hex-api/internal/domain"
	"github.com/naldsonChagas/go-hex-api/internal/ports/in"
)

type CityHandler struct {
	uc in.CityUseCase
}

func NewCityHandler(uc in.CityUseCase) *CityHandler {
	return &CityHandler{uc: uc}
}

// @Summary Health check
// @Tags system
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func (h *CityHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// @Summary Create a new city
// @Tags cities
// @Accept json
// @Produce json
// @Param city body CreateCityRequest true "City data"
// @Success 201 {object} CityResponse
// @Failure 422 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /cities [post]
func (h *CityHandler) CreateCity(w http.ResponseWriter, r *http.Request) {
	var req CreateCityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "invalid JSON body"})
		return
	}
	defer r.Body.Close()

	city, err := h.uc.Create(r.Context(), req.toInput())
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, CityResponseFromDomain(city))
}

// @Summary List all cities
// @Tags cities
// @Produce json
// @Success 200 {array} CityResponse
// @Failure 500 {object} map[string]string
// @Router /cities [get]
func (h *CityHandler) ListCities(w http.ResponseWriter, r *http.Request) {
	cities, err := h.uc.List(r.Context())
	if err != nil {
		log.Printf("list cities: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	responses := make([]CityResponse, len(cities))
	for i, c := range cities {
		responses[i] = CityResponseFromDomain(c)
	}

	writeJSON(w, http.StatusOK, responses)
}

// @Summary Get a city by ID
// @Tags cities
// @Produce json
// @Param id path string true "City UUID"
// @Success 200 {object} CityResponse
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /cities/{id} [get]
func (h *CityHandler) GetCity(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	city, err := h.uc.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, CityResponseFromDomain(city))
}

// @Summary Update a city
// @Tags cities
// @Accept json
// @Produce json
// @Param id path string true "City UUID"
// @Param city body UpdateCityRequest true "City data"
// @Success 200 {object} CityResponse
// @Failure 404 {object} map[string]string
// @Failure 422 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /cities/{id} [put]
func (h *CityHandler) UpdateCity(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req UpdateCityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "invalid JSON body"})
		return
	}
	defer r.Body.Close()

	city, err := h.uc.Update(r.Context(), req.toInput(id))
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, CityResponseFromDomain(city))
}

// @Summary Delete a city
// @Tags cities
// @Param id path string true "City UUID"
// @Success 204 "No Content"
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /cities/{id} [delete]
func (h *CityHandler) DeleteCity(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.uc.Delete(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrCityNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, domain.ErrInvalidLatitude),
		errors.Is(err, domain.ErrInvalidLongitude),
		errors.Is(err, domain.ErrInvalidCoordinates):
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
	default:
		log.Printf("unexpected error: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}
}