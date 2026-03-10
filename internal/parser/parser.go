package parser

import (
	"fmt"
	"strconv"
	"time"

	"github.com/gustavo/goscrap/internal/cnpja"
	"github.com/gustavo/goscrap/internal/model"
)

const dataSourceCNPJa = "cnpja"

// OfficeToCompanyRaw maps the CNPJa API office response to Stage 1 CompanyRaw (before geocoding).
func OfficeToCompanyRaw(r *cnpja.OfficeResponse) model.CompanyRaw {
	raw := model.CompanyRaw{
		DataSource:  dataSourceCNPJa,
		CollectedAt: time.Now().UTC(),
	}
	if r == nil {
		return raw
	}
	raw.CNPJ = r.TaxId
	if r.Company != nil {
		raw.LegalName = r.Company.Name
	}
	if r.Alias != nil && *r.Alias != "" {
		raw.TradeName = *r.Alias
	}
	if r.Status != nil {
		raw.RegistrationStatus = r.Status.Text
	}
	raw.OpeningDate = r.Founded
	for _, p := range r.Phones {
		if p.Area != "" || p.Number != "" {
			raw.Phones = append(raw.Phones, fmt.Sprintf("%s%s", p.Area, p.Number))
		}
	}
	for _, e := range r.Emails {
		if e.Address != "" {
			raw.Emails = append(raw.Emails, e.Address)
		}
	}
	if r.MainActivity != nil {
		raw.MainCNAE = strconv.Itoa(r.MainActivity.Id)
	}
	for _, a := range r.SideActivities {
		raw.SecondaryCNAEs = append(raw.SecondaryCNAEs, strconv.Itoa(a.Id))
	}
	if r.Address != nil {
		raw.Street = r.Address.Street
		raw.Number = r.Address.Number
		raw.District = r.Address.District
		raw.City = r.Address.City
		raw.State = r.Address.State
		raw.PostalCode = r.Address.Zip
		raw.FullAddress = buildFullAddress(r.Address.Street, r.Address.Number, r.Address.District, r.Address.City, r.Address.State, r.Address.Zip)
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
	legalName := ""
	if r.Company != nil {
		legalName = r.Company.Name
	}
	tradeName := ""
	if r.Alias != nil {
		tradeName = *r.Alias
	}
	c := &model.Company{
		Cnpj:  r.TaxId,
		Nome:  firstNonEmpty(tradeName, legalName),
	}
	if len(r.Emails) > 0 && r.Emails[0].Address != "" {
		c.Email = r.Emails[0].Address
	}
	if len(r.Phones) > 0 {
		p := r.Phones[0]
		c.Telefone = fmt.Sprintf("%s%s", p.Area, p.Number)
	}
	if r.Address != nil {
		c.Logradouro = r.Address.Street
		c.Numero = r.Address.Number
		c.Cidade = r.Address.City
		c.Estado = r.Address.State
	}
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
