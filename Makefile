SHELL := /bin/bash
.DEFAULT_GOAL := help
.PHONY: help test lint build dev docs-cli docs-check

help: ## Liệt kê các lệnh make
	@awk 'BEGIN{FS=":.*## "} /^[a-zA-Z0-9_-]+:.*## /{printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

test: ## Unit test (-race), giống CI
	CHECK_ALL=1 scripts/check.sh go-test

lint: ## golangci-lint, luật kiến trúc, gorocheck
	CHECK_ALL=1 scripts/check.sh go-lint

build: ## Build bin/kyuc
	CGO_ENABLED=0 go build -o bin/kyuc ./cmd/kyuc

dev: build ## Chạy nền bằng dữ liệu thử ở ~/.cache/kyuc-dev, không đụng bản đang dùng
	mkdir -p $(HOME)/.cache/kyuc-dev && KYUC_HOME=$(HOME)/.cache/kyuc-dev bin/kyuc serve

docs-cli: ## Sinh lại docs/cli.md từ --help
	go test ./cmd/kyuc -run TestCLIDoc -update

docs-check: ## Kiểm link giữa các file tài liệu
	scripts/docs-check.sh
