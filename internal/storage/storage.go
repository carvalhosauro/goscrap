package storage

import (
	"github.com/gustavo/goscrap/internal/model"
)

// CompanyStorage allows switching between CSV and DuckDB for raw and geo company data.
// Rows are written incrementally to support large volumes (e.g. 100k+ records).
type CompanyStorage interface {
	SaveRaw(company model.CompanyRaw) error
	SaveGeo(company model.CompanyGeo) error
	Close() error
}
