.PHONY: build test lint vet run fmt docker-build docker-up docker-down clean ci

APP_NAME := h24-web-crawler

build:
	go build -o $(APP_NAME) ./cmd/h24-web-crawler

test:
	go test -race -coverprofile=coverage.out ./...

lint:
	golangci-lint run ./...

vet:
	go vet ./...

run:
	go run ./cmd/h24-web-crawler

fmt:
	gofmt -w .

docker-build:
	docker compose build

docker-up:
	docker compose up --build

docker-down:
	docker compose down

clean:
	rm -f $(APP_NAME) coverage.out
	go clean

ci: fmt vet lint test build
