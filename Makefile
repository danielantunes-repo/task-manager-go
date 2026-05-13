.PHONY: run test test-integration build lint docker-up docker-down migrate-up migrate-down migrate-create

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

DB_URL ?= postgres://taskmanager:taskmanager@localhost:5433/taskmanager?sslmode=disable

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down 1

migrate-create:
	migrate create -ext sql -dir migrations -seq $(NAME)
