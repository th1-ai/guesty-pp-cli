.PHONY: build test lint install clean

build:
	go build -o bin/guesty-pp-cli ./cmd/guesty-pp-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/guesty-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/guesty-pp-mcp ./cmd/guesty-pp-mcp

install-mcp:
	go install ./cmd/guesty-pp-mcp

build-all: build build-mcp
