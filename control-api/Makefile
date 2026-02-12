.PHONY: test build run smoke lint

test:
	go test -v -race ./...

build:
	go build -o bin/server ./cmd/server

run: build
	./bin/server

smoke:
	go run ./cmd/smoke

lint:
	go vet ./...
