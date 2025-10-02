.PHONY: help run test build migrate clean lint fmt vet dev docker-up docker-down

help: ## Muestra esta ayuda
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

run: ## Ejecuta el servidor en modo desarrollo
	go run cmd/api/main.go

test: ## Ejecuta todos los tests
	go test -v ./...

test-coverage: ## Ejecuta tests con coverage
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

test-unit: ## Ejecuta solo tests unitarios
	go test -v -short ./...

test-integration: ## Ejecuta tests de integración
	go test -v -run Integration ./...

build: ## Compila la aplicación
	go build -o bin/api cmd/api/main.go

build-linux: ## Compila para Linux
	GOOS=linux GOARCH=amd64 go build -o bin/api-linux cmd/api/main.go

migrate: ## Ejecuta las migraciones
	@echo "Para ejecutar migraciones, usa tu cliente de Supabase o psql:"
	@echo "psql \$$DATABASE_URL -f migrations/001_initial_schema.sql"
	@echo "psql \$$DATABASE_URL -f migrations/002_seed_precios.sql"

clean: ## Limpia archivos generados
	rm -rf bin/
	rm -f coverage.out coverage.html

deps: ## Instala dependencias
	go mod download
	go mod tidy

lint: ## Ejecuta linter (requiere golangci-lint)
	golangci-lint run

fmt: ## Formatea el código
	go fmt ./...

vet: ## Ejecuta go vet
	go vet ./...

dev: ## Ejecuta con hot reload (requiere air - go install github.com/air-verse/air@latest)
	air

docker-up: ## Levanta contenedores Docker (si aplica)
	docker-compose up -d

docker-down: ## Detiene contenedores Docker
	docker-compose down

docker-logs: ## Muestra logs de Docker
	docker-compose logs -f

check: fmt vet lint test ## Ejecuta todas las verificaciones (fmt, vet, lint, test)

.DEFAULT_GOAL := help
