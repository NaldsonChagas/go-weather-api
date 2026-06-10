package domain

import "time"

type City struct {
	ID        string
	Name      string
	Country   string
	Latitude  float64
	Longitude float64
	CreatedAt time.Time
	UpdatedAt time.Time
}