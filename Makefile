.PHONY: up down build up-build

up:
	docker compose up

down:
	docker compose down

build:
	docker compose build

up-build:
	docker compose up --build -d
