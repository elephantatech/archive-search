.PHONY: build run test clean dev deps server cli

BINARY=archive-search

build:
	go build -o $(BINARY) ./cmd/server

cli:
	go build -o $(BINARY)-cli ./cmd/cli

run: build
	./$(BINARY)

dev:
	go run ./cmd/server

test:
	go test ./...

clean:
	rm -f $(BINARY) $(BINARY)-cli
	rm -f data/*.db data/*.db-journal

deps:
	go mod tidy

docker-up:
	docker compose up -d

docker-down:
	docker compose down
