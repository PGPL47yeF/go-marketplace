.PHONY: up down logs test test-integration generate lint

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f backend

test:
	cd backend && go test -race ./...

test-integration:
	cd backend && go test -tags=integration -count=1 -v ./internal/integration/...

# Перегенерировать код sqlc и моки mockery.
generate:
	cd backend && sqlc generate && mockery

lint:
	cd backend && go vet ./... && go vet -tags=integration ./...
