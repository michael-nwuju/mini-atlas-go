SHELL := /bin/sh

APP_ROUTER := mini-atlas-router
APP_SHARD := mini-atlas-shard
APP_CONTROL := mini-atlas-controlplane

.PHONY: all build test clean run compose-up compose-down tidy

all: build

tidy:
	go mod tidy

build: tidy
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/router ./cmd/router
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/shard ./cmd/shard
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/controlplane ./cmd/controlplane

test:
	go test ./...

clean:
	rm -rf bin

run-router:
	go run ./cmd/router -addr :8080

run-shard:
	go run ./cmd/shard -http :8081 -grpc :9091

run-control:
	go run ./cmd/controlplane -addr :8082

compose-up:
	docker compose -f deploy/docker-compose.yml up --build -d

compose-down:
	docker compose -f deploy/docker-compose.yml down -v


