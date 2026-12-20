.PHONY: run test

run:
	go run ./cmd/api

test:
	gotestsum --format testname ./internal/service