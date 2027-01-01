.PHONY: migrate-create migrate-up migrate-down migrate-status run

migrate-create:
	goose -s create $(name) sql

migrate-up:
	goose up

migrate-down:
	goose down

migrate-status:
	goose status

run:
	go run ./cmd/server
