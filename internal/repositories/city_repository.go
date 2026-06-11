package repositories

import (
	"context"

	"github.com/naldsonChagas/go-hex-api/internal/domain"
)

type CityRepository interface {
	Save(ctx context.Context, city domain.City) (domain.City, error)
	FindAll(ctx context.Context) ([]domain.City, error)
	FindByID(ctx context.Context, id string) (domain.City, error)
	Update(ctx context.Context, city domain.City) (domain.City, error)
	Delete(ctx context.Context, id string) error
}