package model

import "time"

// CompanyRaw represents data collected directly from the CNPJa API before geocoding (Stage 1).
// All field names are in English. Saved to data/companies_raw.csv or companies_raw table.
type CompanyRaw struct {
	CNPJ   string
	LegalName  string
	TradeName  string

	MainCNAE       string
	SecondaryCNAEs  []string

	RegistrationStatus string
	OpeningDate         string

	Phones []string
	Emails []string

	Street      string
	Number      string
	District    string
	City        string
	State       string
	PostalCode  string

	FullAddress string

	DataSource string
	CollectedAt time.Time
}
