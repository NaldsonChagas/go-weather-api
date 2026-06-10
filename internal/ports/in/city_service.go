package in

import (
	"context"

	"github.com/naldsonChagas/go-hex-api/internal/domain"
)

type CityUseCase interface {
	Create(ctx context.Context, city domain.City) (domain.City, error)
	List(ctx context.Context) ([]domain.City, error)
	GetByID(ctx context.Context, id string) (domain.City, error)
	Update(ctx context.Context, city domain.City) (domain.City, error)
	Delete(ctx context.Context, id string) error
}