package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/naldsonChagas/go-hex-api/internal/domain"
	"github.com/naldsonChagas/go-hex-api/internal/repositories"
)

var _ repositories.CityRepository = (*CityRepository)(nil)

type CityRepository struct {
	conn *pgx.Conn
}

func NewCityRepository(conn *pgx.Conn) *CityRepository {
	return &CityRepository{conn: conn}
}

func scanCity(row pgx.Row) (domain.City, error) {
	var city domain.City
	err := row.Scan(
		&city.ID,
		&city.Name,
		&city.Country,
		&city.Latitude,
		&city.Longitude,
		&city.CreatedAt,
		&city.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.City{}, domain.ErrCityNotFound
		}
		return domain.City{}, fmt.Errorf("scanning city: %w", err)
	}
	return city, nil
}

func (r *CityRepository) Save(ctx context.Context, city domain.City) (domain.City, error) {
	row := r.conn.QueryRow(ctx,
		`INSERT INTO cities (id, name, country, latitude, longitude, created_at, updated_at)
		 VALUES (COALESCE(NULLIF($1,''), gen_random_uuid()), $2, $3, $4, $5, NOW(), NOW())
		 RETURNING id, name, country, latitude, longitude, created_at, updated_at`,
		city.ID, city.Name, city.Country, city.Latitude, city.Longitude,
	)
	return scanCity(row)
}

func (r *CityRepository) FindAll(ctx context.Context) ([]domain.City, error) {
	rows, err := r.conn.Query(ctx,
		`SELECT id, name, country, latitude, longitude, created_at, updated_at
		 FROM cities ORDER BY created_at`,
	)
	if err != nil {
		return nil, fmt.Errorf("querying cities: %w", err)
	}
	defer rows.Close()

	var cities []domain.City
	for rows.Next() {
		var city domain.City
		err := rows.Scan(
			&city.ID,
			&city.Name,
			&city.Country,
			&city.Latitude,
			&city.Longitude,
			&city.CreatedAt,
			&city.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning city row: %w", err)
		}
		cities = append(cities, city)
	}
	return cities, rows.Err()
}

func (r *CityRepository) FindByID(ctx context.Context, id string) (domain.City, error) {
	row := r.conn.QueryRow(ctx,
		`SELECT id, name, country, latitude, longitude, created_at, updated_at
		 FROM cities WHERE id = $1`,
		id,
	)
	return scanCity(row)
}

func (r *CityRepository) Update(ctx context.Context, city domain.City) (domain.City, error) {
	row := r.conn.QueryRow(ctx,
		`UPDATE cities
		 SET name = $1, country = $2, latitude = $3, longitude = $4, updated_at = NOW()
		 WHERE id = $5
		 RETURNING id, name, country, latitude, longitude, created_at, updated_at`,
		city.Name, city.Country, city.Latitude, city.Longitude, city.ID,
	)
	return scanCity(row)
}

func (r *CityRepository) Delete(ctx context.Context, id string) error {
	_, err := r.conn.Exec(ctx,
		`DELETE FROM cities WHERE id = $1`,
		id,
	)
	if err != nil {
		return fmt.Errorf("deleting city: %w", err)
	}
	return nil
}