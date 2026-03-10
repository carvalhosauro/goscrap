package main

import (
	"bufio"
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gustavo/goscrap/internal/config"
	"github.com/gustavo/goscrap/internal/cnpja"
	"github.com/gustavo/goscrap/internal/state"
	"github.com/gustavo/goscrap/internal/storage"
	"github.com/gustavo/goscrap/internal/worker"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("fatal: %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if cfg.IsFreeAPI() {
		log.Println("using free API (open.cnpja.com) — 5 requests per minute per IP")
	}

	cnpjs, err := readCNPJs(cfg.CNPJsPath)
	if err != nil {
		return err
	}
	if len(cnpjs) == 0 {
		log.Println("no CNPJs to process")
		return nil
	}
	log.Printf("loaded %d CNPJs from %s", len(cnpjs), cfg.CNPJsPath)

	stateMgr := state.NewManager("var/pipeline_state.json")
	if err := stateMgr.Load(); err != nil {
		return err
	}
	stateMgr.SyncFromList(cnpjs)
	pending := stateMgr.GetPending()
	if len(pending) == 0 {
		log.Println("no pending or failed CNPJs to process (pipeline up to date)")
		return nil
	}
	log.Printf("processing %d CNPJs (pending/failed)", len(pending))

	store, err := newCompanyStorage(cfg)
	if err != nil {
		return err
	}
	defer func() {
		if err := store.Close(); err != nil {
			log.Printf("close storage: %v", err)
		}
	}()

	client := cnpja.NewClient(cfg)
	pool, err := worker.NewPool(cfg.Workers, store)
	if err != nil {
		return err
	}
	defer pool.Release()

	ctx, cancel := context.WithTimeout(context.Background(), cfg.PipelineTimeout)
	defer cancel()

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		log.Println("shutdown signal received, cancelling...")
		cancel()
	}()

	start := time.Now()
	result := pool.Run(ctx, pending, client, stateMgr)
	elapsed := time.Since(start)
	log.Printf("done: processed=%d errors=%d duration=%s", result.Processed, result.Errors, elapsed.Round(time.Millisecond))
	return nil
}

func readCNPJs(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		cnpj := normalizeCNPJ(line)
		if cnpj != "" {
			out = append(out, cnpj)
		}
	}
	return out, sc.Err()
}

func normalizeCNPJ(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func newCompanyStorage(cfg *config.Config) (storage.CompanyStorage, error) {
	switch strings.ToLower(cfg.StorageBackend) {
	case "duckdb":
		dbPath := cfg.DataDir + "/companies.duckdb"
		if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
			return nil, err
		}
		return storage.NewDuckDBWriter(dbPath)
	default:
		return storage.NewCSVWriter(cfg.DataDir)
	}
}
