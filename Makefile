SHELL := /bin/bash
GO_BIN ?= go

.PHONY: test build build-local install-local clean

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
