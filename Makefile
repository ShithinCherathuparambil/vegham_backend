COMPOSE=docker compose --env-file .env -f infra/compose.yaml

.PHONY: setup up migrate seed logs test smoke down

setup:
	@if [ ! -f .env ]; then \
		cp .env.example .env; \
		JWT=$$(openssl rand -hex 32); \
		MIG_PW=$$(openssl rand -hex 16); \
		APP_PW=$$(openssl rand -hex 16); \
		sed -i.bak "s|replace-with-at-least-32-bytes-random-secret|$$JWT|g" .env; \
		sed -i.bak "s|replace-with-strong-migrator-password|$$MIG_PW|g" .env; \
		sed -i.bak "s|replace-with-strong-app-password|$$APP_PW|g" .env; \
		rm -f .env.bak; \
		echo "Generated .env with random local secrets."; \
	else \
		echo ".env already exists, skipping."; \
	fi

up:
	$(COMPOSE) up -d --build

migrate:
	$(COMPOSE) run --rm migrate

seed:
	$(COMPOSE) --profile seed run --rm seed

logs:
	$(COMPOSE) logs -f

test:
	cd services/api && go test ./...
	cd apps/admin && npm test

smoke:
	curl -sf http://127.0.0.1:8080/healthz
	curl -sf http://127.0.0.1:8080/readyz

down:
	$(COMPOSE) down
