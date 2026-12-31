DB ?= potok.db
ADDR ?= 127.0.0.1:8080
DEV_PORT ?= 5173
APP := ./cmd/employee-training
.PHONY: dev build test lint seed demo migrate storybook e2e

frontend/node_modules/.installed: frontend/package.json frontend/package-lock.json
	npm --prefix frontend ci
	touch $@

bin/employee-training: $(shell find cmd internal -type f) go.mod go.sum
	go build -o $@ $(APP)

demo: bin/employee-training
	./bin/employee-training -db "$(DB)" -seed-saas

seed: bin/employee-training
	./bin/employee-training -db "$(DB)" -seed-platform

migrate: bin/employee-training
	./bin/employee-training -db "$(DB)" -migrate

dev: frontend/node_modules/.installed bin/employee-training
	@set -e; ./bin/employee-training -db "$(DB)" -addr "$(ADDR)" & server=$$!; \
	trap 'kill "$$server" 2>/dev/null || true' EXIT; \
	sleep 1; kill -0 "$$server"; \
	VITE_PROXY_TARGET=http://$(ADDR) npm --prefix frontend run dev -- --port "$(DEV_PORT)"

build: frontend/node_modules/.installed bin/employee-training
	npm --prefix frontend run build

test: frontend/node_modules/.installed
	go test ./cmd/... ./internal/...
	npm --prefix frontend test

lint: frontend/node_modules/.installed
	test -z "$$(gofmt -l cmd internal)"
	go vet ./cmd/... ./internal/...
	npm --prefix frontend run typecheck
	npm --prefix frontend run lint

storybook: frontend/node_modules/.installed
	npm --prefix frontend run storybook

e2e: build
	npm --prefix frontend run e2e
