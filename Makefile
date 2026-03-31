.PHONY: build test run

build:
	go build -o bin/api ./cmd/api

test:
	go test -race ./...

run:
	go run ./cmd/api
