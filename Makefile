.PHONY: run build test migrate-up migrate-down migrate-create sqlc-gen lint

-include .env

run:
	go run cmd/api/main.go

build:
	go build -o bin/api cmd/api/main.go

test:
	go test ./... -count=1

migrate-up:
	migrate -path db/migrations -database "$(POSTGRES_DSN)" up

migrate-down:
	migrate -path db/migrations -database "$(POSTGRES_DSN)" down 1

migrate-create:
	@read -p "Migration name: " name; \
	migrate create -ext sql -dir db/migrations -seq $$name

sqlc-gen:
	sqlc generate

lint:
	golangci-lint run ./...
