#!/usr/bin/env bash
set -euo pipefail

project_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

cd "${project_dir}/app"
test -z "$(gofmt -l .)"
go test -race ./...

cd "${project_dir}"

if command -v terraform >/dev/null 2>&1; then
  terraform fmt -check -recursive infrastructure
  terraform -chdir=infrastructure/bootstrap init -backend=false
  terraform -chdir=infrastructure/bootstrap validate
  terraform -chdir=infrastructure/environments/dev init -backend=false
  terraform -chdir=infrastructure/environments/dev validate
else
  echo "terraform not installed; skipped Terraform validation"
fi

if command -v kubectl >/dev/null 2>&1; then
  kubectl kustomize k8s/overlays/dev >/dev/null
  kubectl kustomize k8s/overlays/prod >/dev/null
else
  echo "kubectl not installed; skipped manifest rendering"
fi

