.PHONY: build down up restart

build:
	docker compose down --remove-orphans
	
	set DOCKER_BUILDKIT=1
	set COMPOSE_DOCKER_CLI_BUILD=1
	docker compose build
	
	docker compose up -d

down:
	docker compose down --remove-orphans

up:
	docker compose up -d

restart: down up