.PHONY: up down restart seed loadtest

up:
	docker compose up --build

down:
	docker compose down

restart: down up

seed:
	docker compose run --rm app booking-seed

loadtest:
	./scripts/loadtest_slots.sh
