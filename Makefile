SHELL := /bin/bash
ENV := set -a; source .env; set +a; \
  export DATABASE_URL="postgres://$$POSTGRES_USER:$$POSTGRES_PASSWORD@127.0.0.1:5433/$$POSTGRES_DB?sslmode=disable"; \
  export GOOSE_DRIVER=postgres GOOSE_DBSTRING="$$DATABASE_URL"; \
  export HTTP_ADDR=:8081

.PHONY: up run import migrate psql
up:
	docker compose up -d
run:
	$(ENV); go run ./cmd/server
import:
	$(ENV); go run ./cmd/importer $(ARGS)
migrate:
	$(ENV); goose -dir db/migrations up
psql:
	$(ENV); docker compose exec db psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"
