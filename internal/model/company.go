package model

import "context"

// Company holds enriched company data for output (empresas.json).
// All fields are strings to match the required JSON schema.
type Company struct {
	Cnpj       string `json:"cnpj"`
	Nome       string `json:"nome"`
	Telefone   string `json:"telefone"`
	Email      string `json:"email"`
	Logradouro string `json:"logradouro"`
	Numero     string `json:"numero"`
	Cidade     string `json:"cidade"`
	Estado     string `json:"estado"`
	Latitude   string `json:"latitude"`
	Longitude  string `json:"longitude"`
}

// Geocoder converts an address into latitude and longitude.
// Implementations can call external geocoding APIs; for now a no-op stub is used.
type Geocoder interface {
	Geocode(ctx context.Context, logradouro, numero, cidade, estado string) (lat, lng string, err error)
}

// NoopGeocoder implements Geocoder by returning empty coordinates (for future integration).
type NoopGeocoder struct{}

func (NoopGeocoder) Geocode(_ context.Context, _, _, _, _ string) (string, string, error) {
	return "", "", nil
}
