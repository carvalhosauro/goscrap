package storage

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gustavo/goscrap/internal/model"
)

const (
	sliceSep = "|"
)

// CSVWriter implements CompanyStorage by appending rows to data/companies_raw.csv and data/companies_geo.csv.
// Headers are in English (snake_case). Writes are incremental and synced to reduce corruption on crash.
type CSVWriter struct {
	dataDir    string
	rawPath    string
	geoPath    string
	rawFile    *os.File
	geoFile    *os.File
	rawWriter  *csv.Writer
	geoWriter  *csv.Writer
	rawHeader  bool
	geoHeader  bool
	mu         sync.Mutex
}

// NewCSVWriter creates a CSV storage writer. dataDir is typically "data"; files are companies_raw.csv and companies_geo.csv.
func NewCSVWriter(dataDir string) (*CSVWriter, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	rawPath := filepath.Join(dataDir, "companies_raw.csv")
	geoPath := filepath.Join(dataDir, "companies_geo.csv")

	rawFile, err := openAppendOrCreate(rawPath)
	if err != nil {
		return nil, fmt.Errorf("open raw csv: %w", err)
	}
	geoFile, err := openAppendOrCreate(geoPath)
	if err != nil {
		rawFile.Close()
		return nil, fmt.Errorf("open geo csv: %w", err)
	}

	w := &CSVWriter{
		dataDir:   dataDir,
		rawPath:   rawPath,
		geoPath:   geoPath,
		rawFile:   rawFile,
		geoFile:   geoFile,
		rawWriter: csv.NewWriter(rawFile),
		geoWriter: csv.NewWriter(geoFile),
	}
	w.rawHeader = fileEmptyOrNoHeader(rawPath, rawFile)
	w.geoHeader = fileEmptyOrNoHeader(geoPath, geoFile)
	return w, nil
}

func openAppendOrCreate(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
}

func fileEmptyOrNoHeader(path string, f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return true
	}
	return info.Size() == 0
}

var rawCSVHeaders = []string{
	"cnpj", "legal_name", "trade_name", "main_cnae", "secondary_cnaes",
	"registration_status", "opening_date", "phones", "emails",
	"street", "number", "district", "city", "state", "postal_code", "full_address",
	"data_source", "collected_at",
}

var geoCSVHeaders = []string{
	"cnpj", "legal_name", "trade_name", "main_cnae", "secondary_cnaes",
	"phones", "emails",
	"street", "number", "district", "city", "state", "postal_code",
	"latitude", "longitude", "geocode_provider", "geocode_precision",
	"data_source", "collected_at",
}

func (w *CSVWriter) SaveRaw(c model.CompanyRaw) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.rawHeader {
		if err := w.rawWriter.Write(rawCSVHeaders); err != nil {
			return err
		}
		w.rawWriter.Flush()
		if err := w.rawFile.Sync(); err != nil {
			return err
		}
		w.rawHeader = false
	}
	row := []string{
		c.CNPJ, c.LegalName, c.TradeName, c.MainCNAE, joinStrings(c.SecondaryCNAEs),
		c.RegistrationStatus, c.OpeningDate, joinStrings(c.Phones), joinStrings(c.Emails),
		c.Street, c.Number, c.District, c.City, c.State, c.PostalCode, c.FullAddress,
		c.DataSource, formatTime(c.CollectedAt),
	}
	if err := w.rawWriter.Write(row); err != nil {
		return err
	}
	w.rawWriter.Flush()
	return w.rawFile.Sync()
}

func (w *CSVWriter) SaveGeo(c model.CompanyGeo) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.geoHeader {
		if err := w.geoWriter.Write(geoCSVHeaders); err != nil {
			return err
		}
		w.geoWriter.Flush()
		if err := w.geoFile.Sync(); err != nil {
			return err
		}
		w.geoHeader = false
	}
	row := []string{
		c.CNPJ, c.LegalName, c.TradeName, c.MainCNAE, joinStrings(c.SecondaryCNAEs),
		joinStrings(c.Phones), joinStrings(c.Emails),
		c.Street, c.Number, c.District, c.City, c.State, c.PostalCode,
		formatFloat(c.Latitude), formatFloat(c.Longitude), c.GeocodeProvider, c.GeocodePrecision,
		c.DataSource, formatTime(c.CollectedAt),
	}
	if err := w.geoWriter.Write(row); err != nil {
		return err
	}
	w.geoWriter.Flush()
	return w.geoFile.Sync()
}

func (w *CSVWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	var errs []string
	if w.rawWriter != nil {
		w.rawWriter.Flush()
		if w.rawFile != nil {
			if err := w.rawFile.Sync(); err != nil {
				errs = append(errs, "raw sync: "+err.Error())
			}
			if err := w.rawFile.Close(); err != nil {
				errs = append(errs, "raw close: "+err.Error())
			}
			w.rawFile = nil
		}
		w.rawWriter = nil
	}
	if w.geoWriter != nil {
		w.geoWriter.Flush()
		if w.geoFile != nil {
			if err := w.geoFile.Sync(); err != nil {
				errs = append(errs, "geo sync: "+err.Error())
			}
			if err := w.geoFile.Close(); err != nil {
				errs = append(errs, "geo close: "+err.Error())
			}
			w.geoFile = nil
		}
		w.geoWriter = nil
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

func joinStrings(ss []string) string {
	return strings.Join(ss, sliceSep)
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func formatFloat(f float64) string {
	return fmt.Sprintf("%f", f)
}
