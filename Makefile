include .env

CONN_STRING = postgresql://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

MIGRATION_DIRS = internal/db/migrations

ENV_FILE=.env

NOAPP_COMPOSE = docker-compose.noapp.yml
DEV_COMPOSE = docker-compose.dev.yml
PROD_COMPOSE = docker-compose.prod.yml

API_CONTAINER_NAME = shopping-cart-api

# Import database
importdb:
	docker exec -i postgres-db psql -U root -d user-management < ./backupdb-user-managment.sql

# Export database
exportdb:
	docker exec -i postgres-db pg_dump -U root -d user-management > ./backupdb-user-managment.sql

# Run server
server:
	go run ./cmd/api

# Build app
build:
	go build -o bin/myapp.exe ./cmd/api

install-migrate:
	scoop install migrate

install-sqlc:
	scoop install sqlc

# Create a new migration (make migrate-create NAME=profiles)
migrate-create:
	migrate create -ext sql -dir $(MIGRATION_DIRS) -seq $(NAME)

# Run all pending migration
migrate-up:
	migrate -path $(MIGRATION_DIRS) -database "$(CONN_STRING)" up

# Rollback to the last migration
migrate-down:
	migrate -path $(MIGRATION_DIRS) -database "$(CONN_STRING)" down 1

# Rollback N migrations
migrate-down-n:
	migrate -path $(MIGRATION_DIRS) -database "$(CONN_STRING)" down $(N)

# Force migration version
migrate-force:
	migrate -path $(MIGRATION_DIRS) -database "$(CONN_STRING)" force $(VERSION)

# Drop everything (include schema migration)
migrate-drop:
	migrate -path $(MIGRATION_DIRS) -database "$(CONN_STRING)" drop

# Apply specific migration version
migrate-goto:
	migrate -path $(MIGRATION_DIRS) -database "$(CONN_STRING)" goto $(VERSION)

# sqlc
sqlc:
	sqlc generate

# Test rate limiter
test-rate-limiter:
	bombardier -n 20 -c 1 -H 'X-API-Key: 3d5d7cb8-ecc5-4453-9e1e-fc1cc6296afe' http://localhost:8080/api/v1/users/1

# Github set up
create-github-repo:
	powershell -NoProfile -Command "$$project = (pwd).Path; git -C $$project init --object-format=sha1 -b main; if ($$LASTEXITCODE -ne 0) { exit $$LASTEXITCODE }; $$format = git -C $$project rev-parse --show-object-format; if ($$LASTEXITCODE -ne 0 -or $$format -ne 'sha1') { Write-Error 'shopping-cart must use SHA-1; reinitialize its .git directory before continuing'; exit 1 }; $$remotes = git -C $$project remote; if ($$LASTEXITCODE -ne 0) { exit $$LASTEXITCODE }; if ($$remotes -contains 'origin') { git -C $$project remote set-url origin 'https://github.com/cungbac/shopping-cart.git' } else { git -C $$project remote add origin 'https://github.com/cungbac/shopping-cart.git' }; if ($$LASTEXITCODE -ne 0) { exit $$LASTEXITCODE }"

# Build container for noapp
noapp:
	docker compose -f $(NOAPP_COMPOSE) down
	docker compose -f $(NOAPP_COMPOSE) --env-file $(ENV_FILE) up -d --build

# Stop all noapp containers
stop-noapp:
	docker compose -f $(NOAPP_COMPOSE) down

# View logs noapp containers
logs-noapp:
	docker compose -f $(NOAPP_COMPOSE) logs -f --tail=100

# Build container for dev
dev:
	docker compose -f $(DEV_COMPOSE) down
	docker compose -f $(DEV_COMPOSE) --env-file $(ENV_FILE) up --build

# Stop all dev containers
stop-dev:
	docker compose -f $(DEV_COMPOSE) down

# View logs dev containers
logs-dev:
	docker compose -f $(DEV_COMPOSE) logs -f --tail=100

# Build container for production
prod:
	docker compose -f $(PROD_COMPOSE) down
	docker compose -f $(PROD_COMPOSE) --env-file $(ENV_FILE) up -d --build

# Stop all production containers
stop-prod:
	docker compose -f $(PROD_COMPOSE) down

# View logs production containers
logs-prod:
	docker compose -f $(PROD_COMPOSE) logs -f --tail=100

# Go to container
bash:
	docker exec -it $(API_CONTAINER_NAME) /bin/sh

.PHONY: importdb exportdb server migrate-create migrate-up migrate-down migrate-force migrate-goto install-sqlc create-github-repo