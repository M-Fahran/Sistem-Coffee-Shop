# ============================================================================
# Coffeeshop — perintah development
#
#   make up       build image dev + nyalakan semua service
#   make logs     ikuti log aplikasi
#   make migrate  jalankan migrasi
#   make seed     isi data awal
#   make sh       shell di dalam container Go
#   make down     matikan (data tetap)
#   make reset    hapus semua data lalu setup ulang
#   make auth     pastikan Keycloak jalan (sudah ikut `make up`)
#   make prod     build image production
# ============================================================================

.PHONY: up logs migrate seed sh down reset auth prod tidy ps

up:
	docker compose up -d --build
	@echo ""
	@echo "  API      → http://localhost:8080"
	@echo "  Adminer  → http://localhost:8082  (root / 123, server: postgres)"
	@echo "  Mailpit  → http://localhost:8025"
	@echo "  Keycloak → http://localhost:8081  (admin / admin)"
	@echo ""
	@echo "  Log aplikasi: make logs"
	@echo ""

logs:
	docker compose logs -f api

migrate:
	docker compose --profile tools run --rm tools go run ./cmd/migration reset

seed:
	docker compose --profile tools run --rm tools go run ./cmd/seeder

sh:
	docker compose --profile tools run --rm tools sh

tidy:
	docker compose --profile tools run --rm tools go mod tidy

down:
	docker compose down

reset:
	docker compose down -v
	$(MAKE) up

auth:
	docker compose up -d keycloak
	@echo "  Keycloak → http://localhost:8081  (admin / admin)"

prod:
	docker build -f Containerfile --target prod -t coffeeshop-api:prod .

ps:
	docker compose ps