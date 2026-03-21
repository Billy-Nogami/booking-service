.PHONY: up down restart

up:
	docker compose up --build

down:
	docker compose down

restart: down up
