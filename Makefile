.PHONY: build test lint vet run fmt fmt-check docker-build docker-up docker-down clean ci install-hooks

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

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "Files not formatted:" && gofmt -l . && exit 1)

install-hooks:
	@echo "Installing git hooks..."
	@ln -sf ../../scripts/pre-commit .git/hooks/pre-commit
	@chmod +x .git/hooks/pre-commit
	@echo "Pre-commit hook installed."

ci: fmt-check vet lint test build
