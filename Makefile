.PHONY: run run-cli test format lint check build coverage race tidy clean

run:
	gotestsum --format testname ./internal/service
	go run ./cmd/api

run-cli:
	go run ./cmd/cli

test:
	gotestsum --format testname ./...

format:
	go fmt ./...

lint:
	golangci-lint run

check: test lint

build:
	go build -o bin/api ./cmd/api

coverage:
	go test -cover ./...

race:
	go test -race ./...

tidy:
	go mod tidy

clean:
	rm -rf bin/