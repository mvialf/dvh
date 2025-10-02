.PHONY: help run test build migrate clean

help: ## Muestra esta ayuda
	@echo "Comandos disponibles:"
	@echo "  make run       - Ejecuta el servidor"
	@echo "  make test      - Ejecuta los tests"
	@echo "  make build     - Compila la aplicación"
	@echo "  make migrate   - Ejecuta las migraciones"
	@echo "  make clean     - Limpia archivos generados"

run: ## Ejecuta el servidor en modo desarrollo
	go run cmd/api/main.go

test: ## Ejecuta todos los tests
	go test -v ./...

test-coverage: ## Ejecuta tests con coverage
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

build: ## Compila la aplicación
	go build -o bin/api cmd/api/main.go

migrate: ## Ejecuta las migraciones (requiere configurar DATABASE_URL en .env)
	@echo "Para ejecutar migraciones, usa tu cliente de Supabase o psql:"
	@echo "psql \$$DATABASE_URL -f migrations/001_initial_schema.sql"
	@echo "psql \$$DATABASE_URL -f migrations/002_seed_precios.sql"

clean: ## Limpia archivos generados
	rm -rf bin/
	rm -f coverage.out coverage.html

deps: ## Instala dependencias
	go mod download
	go mod tidy

.DEFAULT_GOAL := help
