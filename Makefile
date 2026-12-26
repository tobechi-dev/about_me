SHELL := /bin/sh
.DEFAULT_GOAL := help

GO ?= go
NPM ?= npm
BIN_DIR := bin
BINARY := $(BIN_DIR)/web

.PHONY: help setup dev build test generate css css-watch vendor-fonts vendor-js fmt vet check clean

help:
	@printf '%s\n' \
		'Usage: make <target>' \
		'' \
		'  setup      Install Node dependencies, generate Templ, compile CSS, vendor fonts and htmx' \
		'  dev        Generate Templ, compile CSS, and run the app (go run ./cmd/server)' \
		'  build      Generate assets and build the self-contained binary at bin/web' \
		'  test       Generate assets and run all Go tests' \
		'  generate   Regenerate *_templ.go from *.templ' \
		'  css        Compile and minify assets/css/app.css into web/static/css/app.css' \
		'  css-watch  Recompile CSS on template changes (development)' \
		'  vendor-fonts  Copy pinned font subsets and licences into web/static/fonts' \
		'  vendor-js     Copy pinned htmx from node_modules into web/static/js' \
		'  fmt        Format Go and Templ sources' \
		'  vet        Run go vet' \
		'  check      Verify generated artifacts, formatting, vet, and tests' \
		'  clean      Remove build outputs (bin/)'

# node_modules is refreshed with npm ci whenever either lockfile changes.
node_modules: package.json package-lock.json
	$(NPM) ci --no-audit --no-fund
	@touch node_modules

setup: node_modules generate css vendor-fonts vendor-js

dev: generate css
	$(GO) run ./cmd/server

build: generate css
	@mkdir -p $(BIN_DIR)
	$(GO) build -trimpath -ldflags "-s -w" -o $(BINARY) ./cmd/server

test: generate css
	$(GO) test ./...

generate:
	$(GO) tool templ generate

css: node_modules
	$(NPM) run css

css-watch: node_modules
	$(NPM) run css:watch

vendor-fonts: node_modules
	$(NPM) run vendor:fonts

vendor-js: node_modules
	$(NPM) run vendor:htmx

fmt:
	$(GO) fmt ./...
	$(GO) tool templ fmt .

vet:
	$(GO) vet ./...

check: node_modules
	@set -eu; \
	if ! $(GO) tool templ generate -check; then \
		printf 'Generated Templ files are stale; run make generate and commit the result.\n' >&2; \
		exit 1; \
	fi
	@node ./scripts/vendor-fonts.mjs --check
	@node ./scripts/vendor-htmx.mjs --check
	@set -eu; \
	tmp="$$(mktemp -d)"; \
	trap 'rm -rf "$$tmp"' EXIT; \
	./node_modules/.bin/tailwindcss -i ./assets/css/app.css -o "$$tmp/app.css" --minify >/dev/null; \
	if ! cmp -s web/static/css/app.css "$$tmp/app.css"; then \
		printf 'Compiled CSS is stale; run make css and commit web/static/css/app.css.\n' >&2; \
		exit 1; \
	fi
	@unformatted="$$(gofmt -l cmd internal web)"; \
	if [ -n "$$unformatted" ]; then \
		printf 'Unformatted Go files:\n%s\n' "$$unformatted"; \
		exit 1; \
	fi
	$(GO) vet ./...
	$(GO) test ./...

clean:
	rm -rf $(BIN_DIR)
