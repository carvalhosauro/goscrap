package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/gustavo/goscrap/internal/model"
)

// JSONWriter appends companies to an in-memory slice and flushes to disk (atomic temp+rename)
// so that a crash leaves the last consistent write intact.
type JSONWriter struct {
	path string
	mu   sync.Mutex
	list []model.Company
}

// NewJSONWriter creates a writer that will write the full array to path on each WriteCompany and on Close.
func NewJSONWriter(path string) (*JSONWriter, error) {
	// Load existing file if present, so we can append (e.g. after restart)
	list, err := loadExisting(path)
	if err != nil {
		return nil, err
	}
	return &JSONWriter{path: path, list: list}, nil
}

func loadExisting(path string) ([]model.Company, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var list []model.Company
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, nil
	}
	return list, nil
}

// WriteCompany appends the company and flushes the full array to disk atomically.
func (w *JSONWriter) WriteCompany(ctx context.Context, c *model.Company) error {
	if c == nil {
		return nil
	}
	w.mu.Lock()
	w.list = append(w.list, *c)
	list := append([]model.Company(nil), w.list...)
	w.mu.Unlock()

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	return w.flush(list)
}

func (w *JSONWriter) flush(list []model.Company) error {
	dir := filepath.Dir(w.path)
	tmp, err := os.CreateTemp(dir, "empresas-*.json.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	defer tmp.Close()

	enc := json.NewEncoder(tmp)
	enc.SetIndent("", "  ")
	if err := enc.Encode(list); err != nil {
		return fmt.Errorf("encode json: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("sync temp: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp: %w", err)
	}
	if err := os.Rename(tmpPath, w.path); err != nil {
		return fmt.Errorf("rename temp to output: %w", err)
	}
	return nil
}

// Close flushes any remaining in-memory data to disk.
func (w *JSONWriter) Close() error {
	w.mu.Lock()
	list := w.list
	w.mu.Unlock()
	return w.flush(list)
}
