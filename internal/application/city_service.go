package application

import (
	"context"
	"errors"

	"github.com/naldsonChagas/go-hex-api/internal/domain"
	"github.com/naldsonChagas/go-hex-api/internal/ports/in"
	"github.com/naldsonChagas/go-hex-api/internal/ports/out"
	"github.com/naldsonChagas/go-hex-api/internal/repositories"
)

var _ in.CityUseCase = (*CityUseCase)(nil)

type CityUseCase struct {
	repo          repositories.CityRepository
	weatherClient out.WeatherClient
}

func NewCityUseCase(repo repositories.CityRepository, wc out.WeatherClient) *CityUseCase {
	return &CityUseCase{repo: repo, weatherClient: wc}
}

func (uc *CityUseCase) Create(ctx context.Context, city domain.City) (domain.City, error) {
	if err := domain.ValidateCoordinates(city.Latitude, city.Longitude); err != nil {
		return domain.City{}, err
	}
	valid, err := uc.weatherClient.ValidateCoordinates(ctx, city.Latitude, city.Longitude)
	if err != nil {
		return domain.City{}, err
	}
	if !valid {
		return domain.City{}, domain.ErrInvalidCoordinates
	}
	return uc.repo.Save(ctx, city)
}

func (uc *CityUseCase) List(ctx context.Context) ([]domain.City, error) {
	return uc.repo.FindAll(ctx)
}

func (uc *CityUseCase) GetByID(ctx context.Context, id string) (domain.City, error) {
	city, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrCityNotFound) {
			return domain.City{}, domain.ErrCityNotFound
		}
		return domain.City{}, err
	}
	return city, nil
}

func (uc *CityUseCase) Update(ctx context.Context, city domain.City) (domain.City, error) {
	existing, err := uc.repo.FindByID(ctx, city.ID)
	if err != nil {
		if errors.Is(err, domain.ErrCityNotFound) {
			return domain.City{}, domain.ErrCityNotFound
		}
		return domain.City{}, err
	}
	if domain.ShouldRevalidateCoordinates(existing, city) {
		valid, err := uc.weatherClient.ValidateCoordinates(ctx, city.Latitude, city.Longitude)
		if err != nil {
			return domain.City{}, err
		}
		if !valid {
			return domain.City{}, domain.ErrInvalidCoordinates
		}
	}
	return uc.repo.Update(ctx, city)
}

func (uc *CityUseCase) Delete(ctx context.Context, id string) error {
	if _, err := uc.repo.FindByID(ctx, id); err != nil {
		if errors.Is(err, domain.ErrCityNotFound) {
			return domain.ErrCityNotFound
		}
		return err
	}
	return uc.repo.Delete(ctx, id)
}