package out

import "context"

type WeatherClient interface {
	ValidateCoordinates(ctx context.Context, lat, lon float64) (bool, error)
}