SHELL := /bin/bash
.DEFAULT_GOAL := help
.PHONY: help test lint web web-dev web-types build dev docs-cli docs-check

help: ## Liệt kê các lệnh make
	@awk 'BEGIN{FS=":.*## "} /^[a-zA-Z0-9_-]+:.*## /{printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

test: ## Unit test (-race), giống CI
	CHECK_ALL=1 scripts/check.sh go-test

lint: ## golangci-lint, luật kiến trúc, gorocheck
	CHECK_ALL=1 scripts/check.sh go-lint

web/node_modules: web/package-lock.json
	npm --prefix web ci --ignore-scripts --no-audit --no-fund
	touch web/node_modules

web-types: ## Sinh kiểu TypeScript từ API Go
	go run ./internal/web/gen > web/src/lib/api-types.ts.tmp && mv web/src/lib/api-types.ts.tmp web/src/lib/api-types.ts

web: web/node_modules web-types ## Build giao diện vào internal/web/dist
	npm --prefix web run build

web-dev: web/node_modules ## Chạy Vite, tự tải lại khi sửa; API lấy từ KYUC_WEB (link kyuc web in ra)
	npm --prefix web run dev

build: web ## Build bin/kyuc
	CGO_ENABLED=0 go build -o bin/kyuc ./cmd/kyuc

dev: build ## Chạy nền bằng dữ liệu thử ở ~/.cache/kyuc-dev, không đụng bản đang dùng
	mkdir -p $(HOME)/.cache/kyuc-dev && KYUC_HOME=$(HOME)/.cache/kyuc-dev bin/kyuc serve

docs-cli: ## Sinh lại docs/cli.md từ --help
	go test ./cmd/kyuc -run TestCLIDoc -update

docs-check: ## Kiểm link giữa các file tài liệu
	scripts/docs-check.sh
