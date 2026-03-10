package model

import "time"

// CompanyGeo represents the enriched dataset after the geocoding step (Stage 2).
// All field names are in English. Saved to data/companies_geo.csv or companies_geo table.
type CompanyGeo struct {
	CNPJ      string
	LegalName string
	TradeName string

	MainCNAE       string
	SecondaryCNAEs []string

	Phones []string
	Emails []string

	Street     string
	Number     string
	District   string
	City       string
	State      string
	PostalCode string

	Latitude  float64
	Longitude float64

	GeocodeProvider  string
	GeocodePrecision string

	DataSource string
	CollectedAt time.Time
}
