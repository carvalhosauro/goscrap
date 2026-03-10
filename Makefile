# goscrap — build and run targets
BINARY   := bin/goscrap
MAIN     := cmd/main.go
STATE    := var/pipeline_state.json
DATA_DIR := data

.PHONY: all build run run-fresh test clean deps help clear-state clear-data

all: build

build:
	go build -o $(BINARY) $(MAIN)

run: build
	./$(BINARY)

run-fresh: clear-state clear-data run

test:
	go test ./...

clean:
	rm -f $(BINARY)
	rm -rf $(STATE)
	rm -rf $(DATA_DIR)/*

clear-state:
	rm -rf $(STATE)

clear-data:
	rm -rf $(DATA_DIR)/*

deps:
	go mod tidy
	go mod download

help:
	@echo "goscrap Makefile"
	@echo ""
	@echo "  all         build binary (default)"
	@echo "  build       compile $(BINARY) from $(MAIN)"
	@echo "  run         build and run pipeline"
	@echo "  run-fresh   clear state + data, then run"
	@echo "  test        run tests"
	@echo "  clean       remove binary, state and data"
	@echo "  clear-state remove pipeline state file"
	@echo "  clear-data  remove contents of $(DATA_DIR)"
	@echo "  deps        go mod tidy + download"
	@echo "  help        show this help"
