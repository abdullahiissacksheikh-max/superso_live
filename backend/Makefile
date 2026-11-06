# ============================================================
# Superso Core — Backend Makefile
# ============================================================

.PHONY: tidy build run dev migrate

## Install/update dependencies and generate go.sum
tidy:
	go mod tidy

## Build the binary
build:
	go build -o bin/api ./cmd/api

## Run the server
run:
	go run ./cmd/api

## Run with live reload (requires: go install github.com/air-verse/air@latest)
dev:
	air

## Run the database migration manually (requires psql in PATH)
migrate:
	psql "$(DATABASE_URL)" -f migrations/001_create_admins_table.sql
