INFRA_DIR := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))

PROJECT ?= bugtracker-services
COMPOSE_FILE ?= $(INFRA_DIR)/compose.yaml
OVERRIDE ?=
COMPOSE = docker compose --project-directory "$(INFRA_DIR)" --env-file "$(INFRA_DIR)/.env" -f "$(COMPOSE_FILE)" -p "$(PROJECT)" $(if $(OVERRIDE),-f "$(OVERRIDE)")

.PHONY: run down seed-demo

run:
	$(COMPOSE) -f "$(INFRA_DIR)/compose.dev.yaml" up -d --build

down:
	$(COMPOSE) down

seed-demo:
	$(COMPOSE) exec -T -e DEMO_PASSWORD -e DEMO_MEMBER_EMAIL web bun run - < "$(INFRA_DIR)/seed-demo.mjs"
