.PHONY: run test format lint

run:
	go run ./cmd/api

test:
	gotestsum --format testname ./internal/service

format:
	go fmt ./...

lint:
	golangci-lint run