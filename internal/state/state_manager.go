package state

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gustavo/goscrap/internal/model"
)

const defaultStatePath = "var/pipeline_state.json"

// StateManager loads and saves pipeline state to a JSON file and provides
// concurrency-safe status updates. Safe for 100k+ CNPJs with frequent writes.
type StateManager interface {
	Load() error
	Save() error

	// SyncFromList ensures every CNPJ in the list exists in state; new ones are added as pending.
	SyncFromList(cnpjs []string)

	GetPending() []string
	MarkProcessing(cnpj string)
	MarkCompleted(cnpj string)
	MarkFailed(cnpj string)
}

// Manager implements StateManager with atomic write (temp file + rename) and mutex.
type Manager struct {
	path   string
	states map[string]*model.PipelineState
	mu     sync.RWMutex
}

// NewManager returns a state manager that uses path for the JSON file (e.g. "var/pipeline_state.json").
// The directory is created on first Save if it does not exist.
func NewManager(path string) *Manager {
	if path == "" {
		path = defaultStatePath
	}
	return &Manager{
		path:   path,
		states: make(map[string]*model.PipelineState),
	}
}

// Load reads state from disk. If the file does not exist, state remains empty (call SyncFromList to init).
func (m *Manager) Load() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, err := os.ReadFile(m.path)
	if err != nil {
		if os.IsNotExist(err) {
			m.states = make(map[string]*model.PipelineState)
			return nil
		}
		return fmt.Errorf("read state file: %w", err)
	}
	var list []model.PipelineState
	if err := json.Unmarshal(data, &list); err != nil {
		return fmt.Errorf("decode state file: %w", err)
	}
	m.states = make(map[string]*model.PipelineState, len(list))
	for i := range list {
		m.states[list[i].CNPJ] = &list[i]
	}
	return nil
}

// Save writes state to disk atomically (write to .tmp then rename).
func (m *Manager) Save() error {
	m.mu.RLock()
	list := make([]*model.PipelineState, 0, len(m.states))
	for _, s := range m.states {
		list = append(list, s)
	}
	m.mu.RUnlock()

	// Build JSON array (same order not required; stable order helps diffing)
	payload := make([]model.PipelineState, len(list))
	for i, s := range list {
		payload[i] = *s
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}

	dir := filepath.Dir(m.path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create state dir: %w", err)
	}
	tmpPath := m.path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return fmt.Errorf("write state tmp: %w", err)
	}
	if err := os.Rename(tmpPath, m.path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("rename state file: %w", err)
	}
	return nil
}

// SyncFromList adds any CNPJ from the list that is not yet in state as pending.
func (m *Manager) SyncFromList(cnpjs []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, cnpj := range cnpjs {
		if _, ok := m.states[cnpj]; !ok {
			m.states[cnpj] = &model.PipelineState{
				CNPJ:   cnpj,
				Status: model.StatusPending,
				Attempts: 0,
			}
		}
	}
}

// GetPending returns CNPJs with status pending, failed, or processing (to be processed or retried).
// Processing is included so that after a crash, in-flight CNPJs are retried.
func (m *Manager) GetPending() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []string
	for cnpj, s := range m.states {
		switch s.Status {
		case model.StatusPending, model.StatusFailed, model.StatusProcessing:
			out = append(out, cnpj)
		}
	}
	return out
}

func (m *Manager) updateAndSave(cnpj string, status string, incAttempts bool) {
	m.mu.Lock()
	s, ok := m.states[cnpj]
	if !ok {
		s = &model.PipelineState{CNPJ: cnpj}
		m.states[cnpj] = s
	}
	s.Status = status
	s.LastAttempt = time.Now().UTC()
	if incAttempts {
		s.Attempts++
	}
	m.mu.Unlock()
	if err := m.Save(); err != nil {
		log.Printf("[STATE] save failed: %v", err)
	}
}

// MarkProcessing sets status to processing and persists immediately.
func (m *Manager) MarkProcessing(cnpj string) {
	log.Printf("Processing CNPJ: %s", cnpj)
	m.updateAndSave(cnpj, model.StatusProcessing, false)
}

// MarkCompleted sets status to completed and persists immediately.
func (m *Manager) MarkCompleted(cnpj string) {
	log.Printf("Completed CNPJ: %s", cnpj)
	m.updateAndSave(cnpj, model.StatusCompleted, false)
}

// MarkFailed sets status to failed, increments attempts, and persists immediately.
func (m *Manager) MarkFailed(cnpj string) {
	log.Printf("Failed CNPJ: %s", cnpj)
	m.updateAndSave(cnpj, model.StatusFailed, true)
}

// Ensure Manager implements StateManager.
var _ StateManager = (*Manager)(nil)
