#!/usr/bin/env bash
set -euo pipefail

aws_region="${AWS_REGION:-us-west-2}"
cluster_name="${CLUSTER_NAME:-cloudcart-dev}"

aws eks update-kubeconfig --region "${aws_region}" --name "${cluster_name}"
kubectl cluster-info
kubectl get nodes

