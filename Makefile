.PHONY: help run build test clean docker-up docker-down

help:
	@echo "Task Management API - Kullanılabilir Komutlar:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

run: ## Uygulamayı çalıştırır
	go run cmd/api/main.go

build: ## Binary oluşturur
	go build -o task-management-api cmd/api/main.go

test: ## Testleri çalıştırır
	go test -v ./...

clean: ## Build dosyalarını temizler
	rm -f task-management-api

docker-up: ## Docker container'ları başlatır
	docker-compose up -d
	@echo "⏳ MySQL hazır oluyor..."
	@sleep 15
	@echo "✅ Hazır!"

docker-down: ## Docker container'ları durdurur
	docker-compose down

docker-clean: ## Docker'ı temizler
	docker-compose down -v

deps: ## Dependencies indirir
	go mod download
	go mod tidy

fmt: ## Kodu formatlar
	go fmt ./...

lint: ## Linter çalıştırır
	golangci-lint run

dev: docker-up run ## Docker + run

.DEFAULT_GOAL := help
