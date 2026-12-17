# ============================================================
# Superso Core — Backend Makefile
# ============================================================

# Project-scoped toolchain wrapper: ignores cgo flags meant for other projects.
GO := ../local/go.sh

.PHONY: tidy build test vet run dev migrate

## Install/update dependencies and generate go.sum
tidy:
	$(GO) mod tidy

## Build the binary
build:
	$(GO) build -o bin/api ./cmd/api

## Run all tests
test:
	$(GO) test ./...

## Static checks
vet:
	$(GO) vet ./...

## Run the server
run:
	$(GO) run ./cmd/api

## Run with live reload (requires: go install github.com/air-verse/air@latest)
dev:
	air

## Run the database migration manually (requires psql in PATH)
migrate:
	psql "$(DATABASE_URL)" -f migrations/001_create_admins_table.sql
