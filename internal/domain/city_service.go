package domain

func ValidateCoordinates(lat, lon float64) error {
	if lat < -90 || lat > 90 {
		return ErrInvalidLatitude
	}
	if lon < -180 || lon > 180 {
		return ErrInvalidLongitude
	}
	return nil
}

func ShouldRevalidateCoordinates(old, new City) bool {
	return old.Latitude != new.Latitude || old.Longitude != new.Longitude
}