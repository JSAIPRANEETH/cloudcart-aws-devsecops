SHELL := /usr/bin/env bash
.DEFAULT_GOAL := help

.PHONY: help test run build fmt validate manifests check

help: ## Show available commands
	@awk 'BEGIN {FS = ":.*## "; printf "Usage: make <target>\n\n"} /^[a-zA-Z_-]+:.*?## / {printf "  %-14s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

test: ## Run application unit tests
	cd app && go test -race ./...

run: ## Run the application locally
	cd app && go run ./cmd/server

build: ## Build the application binary
	mkdir -p bin
	cd app && CGO_ENABLED=0 go build -trimpath -o ../bin/cloudcart ./cmd/server

fmt: ## Format Go and Terraform files
	cd app && gofmt -w $$(find . -name '*.go' -type f)
	terraform fmt -recursive infrastructure

validate: ## Validate Terraform configuration
	terraform -chdir=infrastructure/bootstrap init -backend=false
	terraform -chdir=infrastructure/bootstrap validate
	terraform -chdir=infrastructure/environments/dev init -backend=false
	terraform -chdir=infrastructure/environments/dev validate

manifests: ## Render Kubernetes development manifests
	kubectl kustomize k8s/overlays/dev

check: test validate manifests ## Run all local validation

