SHELL := /bin/bash
GO_BIN ?= go

.PHONY: setup lint test build build-local install-local clean

setup:
	$(GO_BIN) mod download

lint:
	$(GO_BIN) vet ./...

test:
	$(GO_BIN) test ./...

build:
	mkdir -p dist
	$(GO_BIN) build -o dist/gh-multiagent .

build-local:
	$(GO_BIN) build -o gh-multiagent .

install-local: build-local
	gh extension install . --force

clean:
	rm -f gh-multiagent
	rm -rf dist
