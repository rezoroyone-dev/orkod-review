.PHONY: build down up restart

build:
	docker compose down --remove-orphans
	docker compose build
	docker compose up -d

down:
	docker compose down --remove-orphans

up:
	docker compose up -d

restart: down up