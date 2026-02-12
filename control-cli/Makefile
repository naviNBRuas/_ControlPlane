BINARY_NAME=controlctl

.PHONY: all build test clean lint

all: build test

build:
	go build -o $(BINARY_NAME) .

test:
	go test -v ./...

clean:
	go clean
	rm -f $(BINARY_NAME)
	rm -f resource.json

lint:
	go vet ./...
