package worker

import (
	"context"
	"log"
	"sync"
	"sync/atomic"

	"github.com/gustavo/goscrap/internal/cnpja"
	"github.com/gustavo/goscrap/internal/parser"
	"github.com/gustavo/goscrap/internal/state"
	"github.com/gustavo/goscrap/internal/storage"
	"github.com/panjf2000/ants/v2"
)

// Pool runs CNPJ enrichment tasks using a fixed number of workers.
// Uses CompanyStorage for Stage 1 (raw) and Stage 2 (geo) data.
// If StateManager is set, only pending/failed CNPJs are processed and state is updated on each step.
type Pool struct {
	size  int
	pool  *ants.Pool
	store storage.CompanyStorage
}

// RunResult holds counts after Run completes.
type RunResult struct {
	Processed int64
	Errors    int64
}

// NewPool creates a worker pool with size workers. Call Run then Release when done.
func NewPool(size int, store storage.CompanyStorage) (*Pool, error) {
	pool, err := ants.NewPool(size, ants.WithPreAlloc(true))
	if err != nil {
		return nil, err
	}
	return &Pool{size: size, pool: pool, store: store}, nil
}

// Run processes each CNPJ in parallel: fetch from API, parse to CompanyRaw, SaveRaw, then SaveGeo (stub geocode).
// If stateMgr is non-nil, state is updated: MarkProcessing before work, MarkCompleted on success, MarkFailed on error.
// It blocks until ctx is done or all CNPJs are processed. Rate limiting is done inside the client.
func (p *Pool) Run(ctx context.Context, cnpjs []string, client *cnpja.Client, stateMgr state.StateManager) RunResult {
	var processed, errCount atomic.Int64
	var wg sync.WaitGroup

	for _, cnpj := range cnpjs {
		cnpj := cnpj
		wg.Add(1)
		err := p.pool.Submit(func() {
			defer wg.Done()
			if ctx.Err() != nil {
				return
			}
			if stateMgr != nil {
				stateMgr.MarkProcessing(cnpj)
			}
			office, err := client.GetOffice(ctx, cnpj)
			if err != nil {
				log.Printf("[ERR] cnpj=%s: %v", cnpj, err)
				if stateMgr != nil {
					stateMgr.MarkFailed(cnpj)
				}
				errCount.Add(1)
				return
			}
			raw := parser.OfficeToCompanyRaw(office)
			if raw.CNPJ == "" {
				raw.CNPJ = cnpj
			}
			if err := p.store.SaveRaw(raw); err != nil {
				log.Printf("[ERR] save raw cnpj=%s: %v", cnpj, err)
				if stateMgr != nil {
					stateMgr.MarkFailed(cnpj)
				}
				errCount.Add(1)
				return
			}
			geo := parser.RawToCompanyGeo(raw, 0, 0, "none", "")
			if err := p.store.SaveGeo(geo); err != nil {
				log.Printf("[ERR] save geo cnpj=%s: %v", cnpj, err)
				if stateMgr != nil {
					stateMgr.MarkFailed(cnpj)
				}
				errCount.Add(1)
				return
			}
			if stateMgr != nil {
				stateMgr.MarkCompleted(cnpj)
			}
			processed.Add(1)
		})
		if err != nil {
			wg.Done()
			log.Printf("[ERR] submit cnpj=%s: %v", cnpj, err)
			errCount.Add(1)
		}
	}

	wg.Wait()
	return RunResult{
		Processed: processed.Load(),
		Errors:    errCount.Load(),
	}
}

// Release releases the pool; call once when the pool is no longer needed.
func (p *Pool) Release() {
	p.pool.Release()
}
