package model

import "time"

// PipelineState represents the status of a single CNPJ in the pipeline.
// Valid Status values: "pending", "processing", "completed", "failed".
type PipelineState struct {
	CNPJ        string    `json:"cnpj"`
	Status      string    `json:"status"`
	Attempts    int       `json:"attempts"`
	LastAttempt time.Time `json:"last_attempt,omitempty"` // omitted when zero (e.g. pending with no attempt yet)
}

// Status constants for PipelineState.
const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusCompleted  = "completed"
	StatusFailed     = "failed"
)
