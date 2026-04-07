.PHONY: build run docker-build docker-run docker-down migrate

build:
	go build -o bin/server ./cmd/server

run:
	go run ./cmd/server

docker-build:
	docker build -t booking-service -f server.Dockerfile .

docker-up:
	docker-compose -f deployments/docker-compose.yml up -d

docker-down:
	docker-compose -f deployments/docker-compose.yml down -v

migrate:
	go run ./cmd/migrate