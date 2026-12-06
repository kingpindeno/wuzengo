.PHONY: build test lint run clean dev tidy release

build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/c2server ./cmd/c2server

build-all:
	goreleaser build --snapshot --clean

test:
	go test -v -race -count=1 ./...

test-integration:
	go test -v -tags=integration ./...

lint:
	golangci-lint run ./...
	gofumpt -l -e .
	govulncheck ./...

run: build
	./bin/c2server

dev:
	air -c .air.toml

tidy:
	go mod tidy
	go mod verify

clean:
	rm -rf bin data/badger

release:
	goreleaser release --clean