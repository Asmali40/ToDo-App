.PHONY: run test format

run:
	go run ./cmd/api

test:
	gotestsum --format testname ./internal/service

format:
	go fmt ./...