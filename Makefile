.PHONY: run build test vet fmt tidy clean help

## run: start the server (loads .env via the app config)
run:
	go run ./cmd/server

## build: compile binary to bin/server
build:
	mkdir -p bin
	go build -o bin/server ./cmd/server

## test: run all tests
test:
	go test ./...

## vet: run go vet
vet:
	go vet ./...

## fmt: format Go code
fmt:
	gofmt -w cmd internal

## tidy: tidy go.mod/go.sum
tidy:
	go mod tidy

## clean: remove build artifacts
clean:
	rm -rf bin

## help: show available targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/^## //'
