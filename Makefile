.PHONY: run test test-integration build lint docker-up docker-down

run:
	go run ./cmd/api

test:
	go test ./... -race -cover

test-integration:
	go test ./... -tags=integration -race -count=1

build:
	go build -o bin/api ./cmd/api

lint:
	golangci-lint run

docker-up:
	docker compose up -d

docker-down:
	docker compose down
