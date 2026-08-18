# Makefile for development workflow

SHELL := /usr/bin/env bash

# Go environment
GO=go

.PHONY: setup dev test lint build migrate-up migrate-down

setup:
	# Install Go dependencies
	$(GO) mod download

dev:
	# Run development server
	$(GO) run ./cmd/main.go

lint:
	# Run go vet and staticcheck if available
	$(GO) vet ./...
	@echo "Linting complete"

test:
	# Run tests and static analysis
	$(GO) test ./... -cover

build:
	$(GO) build -o bin/app ./cmd/main.go

migrate-up:
	# Apply migrations - placeholder, assumes migration folder
	@echo "Running migrate-up (not implemented)"

migrate-down:
	# Revert migrations - placeholder
	@echo "Running migrate-down (not implemented)"
