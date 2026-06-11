package http

import (
	"time"

	"github.com/naldsonChagas/go-hex-api/internal/domain"
)

type CreateCityRequest struct {
	Name      string  `json:"name"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (r CreateCityRequest) toInput() domain.City {
	return domain.City{
		Name:      r.Name,
		Country:   r.Country,
		Latitude:  r.Latitude,
		Longitude: r.Longitude,
	}
}

type UpdateCityRequest struct {
	Name      string  `json:"name"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (r UpdateCityRequest) toInput(id string) domain.City {
	return domain.City{
		ID:        id,
		Name:      r.Name,
		Country:   r.Country,
		Latitude:  r.Latitude,
		Longitude: r.Longitude,
	}
}

type CityResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Country   string    `json:"country"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func CityResponseFromDomain(city domain.City) CityResponse {
	return CityResponse{
		ID:        city.ID,
		Name:      city.Name,
		Country:   city.Country,
		Latitude:  city.Latitude,
		Longitude: city.Longitude,
		CreatedAt: city.CreatedAt,
		UpdatedAt: city.UpdatedAt,
	}
}