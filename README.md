# CloudCart AWS DevSecOps Platform

CloudCart is an end-to-end reference platform for delivering a containerized Go service to Amazon EKS. It combines infrastructure as code, hardened Kubernetes workloads, immutable container releases, GitHub Actions, Argo CD, and Prometheus-compatible metrics in one portfolio project.

**Maintainer:** Sai Praneeth  
**Purpose:** Hands-on DevOps and platform engineering portfolio project  
**License:** MIT

> This repository contains deployable cloud resources that can generate AWS charges. Review the plan and the [cost controls](docs/deployment.md#cost-and-cleanup) before applying it.

## What makes this implementation different

- A custom dependency-free Go storefront API and web interface with tests, structured logs, health probes, graceful shutdown, and Prometheus metrics.
- Reusable Terraform modules for a two-AZ VPC, private EKS worker nodes, an encrypted ECR repository, KMS secret encryption, control-plane audit logs, and native S3 state locking.
- A non-root, read-only container and Kubernetes restricted Pod Security configuration.
- Rolling deployments, topology spreading, resource controls, horizontal autoscaling, a disruption budget, and a default-deny application network policy.
- GitHub Actions with AWS OIDC authentication, container SBOM/provenance, Trivy scanning, immutable SHA tags, and automated GitOps manifest updates.
- Argo CD reconciliation instead of direct CI access to the Kubernetes cluster.

## Architecture

```mermaid
flowchart TD
    Dev[Developer] --> GH[GitHub Actions]
    GH --> ECR[Amazon ECR]
    GH --> Git[GitOps manifests]
    Git --> Argo[Argo CD]
    Argo --> EKS[Amazon EKS]
    ECR --> EKS
    User[User] --> ALB[Application Load Balancer]
    ALB --> EKS
    TF[Terraform] --> AWS[VPC, EKS, ECR, KMS]
```

The EKS control plane spans AWS-managed availability zones. Worker nodes run only in private subnets and reach public services through a single development NAT gateway. See [architecture.md](docs/architecture.md) for the trust boundaries and delivery flow.

## Repository layout

| Path | Purpose |
|---|---|
| `app/` | Go service, static interface, unit tests, and multi-stage container build |
| `infrastructure/bootstrap/` | Versioned and encrypted S3 Terraform backend |
| `infrastructure/modules/` | Reusable VPC, EKS, and ECR modules |
| `infrastructure/environments/dev/` | Composed development environment |
| `k8s/base/` | Hardened application resources shared across environments |
| `k8s/overlays/` | Development and production Kustomize configuration |
| `gitops/` | Argo CD application definition |
| `monitoring/` | Optional Prometheus Operator `ServiceMonitor` |
| `.github/workflows/` | CI, container release, and controlled Terraform deployment |

## Run locally

Requirements: Go 1.26+ and optionally Docker.

```bash
make test
make run
```

Open `http://localhost:8080`. Useful endpoints:

- `/api/products`
- `/healthz`
- `/readyz`
- `/metrics`

Build the same image used by CI:

```bash
docker build -t cloudcart:local app
docker run --rm -p 8080:8080 cloudcart:local
```

## Deploy to AWS

1. Authenticate to an AWS sandbox or development account.
2. Create the S3 backend from `infrastructure/bootstrap`.
3. Copy and edit the two example configuration files in `infrastructure/environments/dev`.
4. Apply the development Terraform plan.
5. Configure `kubectl`, install the AWS Load Balancer Controller and Argo CD, and apply `gitops/application.yaml`.

The exact commands, required repository variables, validation steps, and cleanup procedure are in [deployment.md](docs/deployment.md).

## Validation

Run all checks available on your workstation:

```bash
./scripts/check.sh
```

CI independently checks Go formatting and tests, builds the container, validates Terraform, renders both Kustomize overlays, and scans the repository for high and critical infrastructure misconfigurations.

## Security model

The project intentionally avoids stored AWS access keys. GitHub Actions assumes an AWS IAM role through short-lived OIDC credentials. Workloads run without root, Linux capabilities, writable root filesystems, or Kubernetes API tokens. See [security.md](docs/security.md) for controls and remaining production work.

## Learning reference

The project scope was inspired by the learning objectives in [Abhishek Veeramalla's Ultimate DevOps Project AWS repository](https://github.com/iam-veeramalla/ultimate-devops-project-aws). This repository is a clean-room implementation: it does not contain the original course notes or source files. See [NOTICE](NOTICE) and [ADR-0001](docs/decisions/0001-clean-room-implementation.md).
