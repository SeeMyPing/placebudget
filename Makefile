# Development commands. They only need Docker: Go runs in the "app" container.
.PHONY: up test lint migrate

TEST_DATABASE_URL = postgres://placebudget:placebudget@postgres:5432/placebudget_test?sslmode=disable

up:
	docker compose up

test:
	docker compose run --rm --env DATABASE_URL='$(TEST_DATABASE_URL)' app scripts/check.sh test

lint:
	docker compose run --rm --no-deps app scripts/check.sh lint

migrate:
	docker compose run --rm --env APP_ROLE=migrate app
