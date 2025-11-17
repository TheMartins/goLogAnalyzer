BINARY=cmd/gologan

.PHONY: build test

build:
	go build -o gologan ./cmd/gologan

test:
	go test ./...
