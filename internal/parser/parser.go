package parser

import (
	"time"

	"github.com/gustavo/goscrap/internal/cnpja"
	"github.com/gustavo/goscrap/internal/model"
)

const dataSourceCNPJa = "cnpja"

// OfficeToCompanyRaw maps the CNPJa API office response to Stage 1 CompanyRaw (before geocoding).
func OfficeToCompanyRaw(r *cnpja.OfficeResponse) model.CompanyRaw {
	raw := model.CompanyRaw{
		DataSource: dataSourceCNPJa,
		CollectedAt: time.Now().UTC(),
	}
	if r == nil {
		return raw
	}
	raw.CNPJ = r.TaxId
	raw.LegalName = r.RazaoSocial
	raw.TradeName = r.NomeFantasia
	raw.RegistrationStatus = r.SituacaoCadastral
	raw.OpeningDate = r.DataAbertura
	raw.Phones = append([]string(nil), r.Telefones...)
	if r.Email != "" {
		raw.Emails = []string{r.Email}
	}
	if r.MainCnae != nil {
		raw.MainCNAE = r.MainCnae.Code
	}
	for _, s := range r.CnaeSecundarios {
		if s.Code != "" {
			raw.SecondaryCNAEs = append(raw.SecondaryCNAEs, s.Code)
		}
	}
	if r.Address != nil {
		raw.Street = r.Address.Logradouro
		raw.Number = r.Address.Numero
		raw.District = r.Address.Bairro
		raw.City = r.Address.Municipio
		raw.State = r.Address.Uf
		raw.PostalCode = r.Address.Cep
		raw.FullAddress = buildFullAddress(r.Address.Logradouro, r.Address.Numero, r.Address.Bairro, r.Address.Municipio, r.Address.Uf, r.Address.Cep)
	}
	return raw
}

func buildFullAddress(street, number, district, city, state, postalCode string) string {
	var parts []string
	if street != "" {
		parts = append(parts, street)
	}
	if number != "" {
		parts = append(parts, number)
	}
	if district != "" {
		parts = append(parts, district)
	}
	if city != "" {
		parts = append(parts, city)
	}
	if state != "" {
		parts = append(parts, state)
	}
	if postalCode != "" {
		parts = append(parts, postalCode)
	}
	return joinSpace(parts)
}

func joinSpace(ss []string) string {
	if len(ss) == 0 {
		return ""
	}
	s := ss[0]
	for i := 1; i < len(ss); i++ {
		s += " " + ss[i]
	}
	return s
}

// RawToCompanyGeo converts CompanyRaw to CompanyGeo (Stage 2) with optional geocoding results.
// Use lat, lng 0 and provider "none" when geocoding is not yet implemented.
func RawToCompanyGeo(raw model.CompanyRaw, lat, lng float64, geocodeProvider, geocodePrecision string) model.CompanyGeo {
	return model.CompanyGeo{
		CNPJ:              raw.CNPJ,
		LegalName:         raw.LegalName,
		TradeName:         raw.TradeName,
		MainCNAE:          raw.MainCNAE,
		SecondaryCNAEs:    append([]string(nil), raw.SecondaryCNAEs...),
		Phones:            append([]string(nil), raw.Phones...),
		Emails:            append([]string(nil), raw.Emails...),
		Street:            raw.Street,
		Number:            raw.Number,
		District:          raw.District,
		City:              raw.City,
		State:             raw.State,
		PostalCode:        raw.PostalCode,
		Latitude:          lat,
		Longitude:         lng,
		GeocodeProvider:   geocodeProvider,
		GeocodePrecision:  geocodePrecision,
		DataSource:        raw.DataSource,
		CollectedAt:       raw.CollectedAt,
	}
}

// OfficeToCompany maps the CNPJa API office response to the legacy Company model (empresas.json).
func OfficeToCompany(r *cnpja.OfficeResponse) *model.Company {
	if r == nil {
		return &model.Company{}
	}
	c := &model.Company{
		Cnpj:  r.TaxId,
		Nome:  firstNonEmpty(r.NomeFantasia, r.RazaoSocial),
		Email: r.Email,
	}
	if len(r.Telefones) > 0 {
		c.Telefone = r.Telefones[0]
	}
	if r.Address != nil {
		c.Logradouro = r.Address.Logradouro
		c.Numero = r.Address.Numero
		c.Cidade = r.Address.Municipio
		c.Estado = r.Address.Uf
	}
	c.Latitude = r.Latitude
	c.Longitude = r.Longitude
	return c
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}
