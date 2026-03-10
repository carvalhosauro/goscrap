package storage

import (
	"database/sql"
	"fmt"
	"sync"

	"github.com/gustavo/goscrap/internal/model"
	_ "github.com/marcboeker/go-duckdb"
)

// DuckDBWriter implements CompanyStorage by writing to data/companies.duckdb (tables companies_raw, companies_geo).
// Slices are stored as pipe-separated TEXT. Writes are incremental (one row per Save).
type DuckDBWriter struct {
	db *sql.DB
	mu sync.Mutex
}

// NewDuckDBWriter opens or creates data/companies.duckdb and ensures tables exist.
func NewDuckDBWriter(dbPath string) (*DuckDBWriter, error) {
	db, err := sql.Open("duckdb", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open duckdb: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping duckdb: %w", err)
	}
	w := &DuckDBWriter{db: db}
	if err := w.createTables(); err != nil {
		db.Close()
		return nil, err
	}
	return w, nil
}

func (w *DuckDBWriter) createTables() error {
	rawSchema := `CREATE TABLE IF NOT EXISTS companies_raw (
		cnpj TEXT,
		legal_name TEXT,
		trade_name TEXT,
		main_cnae TEXT,
		secondary_cnaes TEXT,
		registration_status TEXT,
		opening_date TEXT,
		phones TEXT,
		emails TEXT,
		street TEXT,
		number TEXT,
		district TEXT,
		city TEXT,
		state TEXT,
		postal_code TEXT,
		full_address TEXT,
		data_source TEXT,
		collected_at TIMESTAMP
	)`
	if _, err := w.db.Exec(rawSchema); err != nil {
		return fmt.Errorf("create companies_raw: %w", err)
	}
	geoSchema := `CREATE TABLE IF NOT EXISTS companies_geo (
		cnpj TEXT,
		legal_name TEXT,
		trade_name TEXT,
		main_cnae TEXT,
		secondary_cnaes TEXT,
		phones TEXT,
		emails TEXT,
		street TEXT,
		number TEXT,
		district TEXT,
		city TEXT,
		state TEXT,
		postal_code TEXT,
		latitude DOUBLE,
		longitude DOUBLE,
		geocode_provider TEXT,
		geocode_precision TEXT,
		data_source TEXT,
		collected_at TIMESTAMP
	)`
	if _, err := w.db.Exec(geoSchema); err != nil {
		return fmt.Errorf("create companies_geo: %w", err)
	}
	return nil
}

func (w *DuckDBWriter) SaveRaw(c model.CompanyRaw) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	_, err := w.db.Exec(`INSERT INTO companies_raw (
		cnpj, legal_name, trade_name, main_cnae, secondary_cnaes,
		registration_status, opening_date, phones, emails,
		street, number, district, city, state, postal_code, full_address,
		data_source, collected_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.CNPJ, c.LegalName, c.TradeName, c.MainCNAE, joinStrings(c.SecondaryCNAEs),
		c.RegistrationStatus, c.OpeningDate, joinStrings(c.Phones), joinStrings(c.Emails),
		c.Street, c.Number, c.District, c.City, c.State, c.PostalCode, c.FullAddress,
		c.DataSource, c.CollectedAt,
	)
	if err != nil {
		return fmt.Errorf("insert raw: %w", err)
	}
	return nil
}

func (w *DuckDBWriter) SaveGeo(c model.CompanyGeo) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	_, err := w.db.Exec(`INSERT INTO companies_geo (
		cnpj, legal_name, trade_name, main_cnae, secondary_cnaes,
		phones, emails, street, number, district, city, state, postal_code,
		latitude, longitude, geocode_provider, geocode_precision,
		data_source, collected_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.CNPJ, c.LegalName, c.TradeName, c.MainCNAE, joinStrings(c.SecondaryCNAEs),
		joinStrings(c.Phones), joinStrings(c.Emails),
		c.Street, c.Number, c.District, c.City, c.State, c.PostalCode,
		c.Latitude, c.Longitude, c.GeocodeProvider, c.GeocodePrecision,
		c.DataSource, c.CollectedAt,
	)
	if err != nil {
		return fmt.Errorf("insert geo: %w", err)
	}
	return nil
}

func (w *DuckDBWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.db == nil {
		return nil
	}
	err := w.db.Close()
	w.db = nil
	if err != nil {
		return fmt.Errorf("close duckdb: %w", err)
	}
	return nil
}

// Ensure both writers implement CompanyStorage.
var (
	_ CompanyStorage = (*CSVWriter)(nil)
	_ CompanyStorage = (*DuckDBWriter)(nil)
)
