# Makefile – helper targets

GO ?= go

build:
	$(GO) build -o bin/app ./cmd/main.go

run:
	$(GO) run ./cmd/main.go

clean:
	rm -f bin/app

install:
	$(GO) mod download
	$(GO) mod verify

.PHONY: build run clean install
