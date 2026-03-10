build:
	go build -o goscrap cmd/main.go

run:
	./goscrap

run-fresh:
	make clear-state && \
	make clear-data && \
	make run

clear-state:
	rm -rf var/pipeline_state.json

clear-data:
	rm -rf data/*