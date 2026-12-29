.PHONY: run test format lint

run:
	gotestsum --format testname ./internal/service
	go run ./cmd/api

test:
	gotestsum --format testname ./internal/service

format:
	go fmt ./...

lint:
	golangci-lint run