APP := healsens-fhirmcp

.PHONY: build test lint tidy sync-core

build:
	go build -o bin/$(APP) ./cmd/healsens-fhirmcp

test:
	go test ./...

lint:
	golangci-lint run ./...

tidy:
	go mod tidy

sync-core:
	./scripts/sync_fhir_core_defs.sh
