# Architecture

## Delivery path

1. A pull request runs application tests, Terraform validation, Kubernetes rendering, and Trivy configuration scanning.
2. A merge to `main` builds the container, publishes a SHA-tagged image to ECR, generates provenance and an SBOM, scans the image, and updates the development Kustomize overlay.
3. Argo CD detects the Git change and reconciles the declared state into EKS.
4. The AWS Load Balancer Controller maps the public ALB ingress to the private application pods.
5. Prometheus can scrape the service's `/metrics` endpoint through the optional `ServiceMonitor`.

CI does not hold Kubernetes credentials. This separates artifact creation from deployment and leaves Git as the auditable desired-state record.

## AWS network

| Layer | Placement | Responsibility |
|---|---|---|
| Application Load Balancer | Public subnets | Public HTTP/HTTPS entry point |
| EKS control plane endpoints | AWS managed, private plus restricted public access | Kubernetes API |
| Managed node group | Private subnets across two AZs | Application and platform workloads |
| NAT gateway | One public subnet | Cost-conscious development egress |
| ECR and S3 | AWS regional services | Container images and Terraform state |

The development topology deliberately uses one NAT gateway to limit cost. A production deployment should use one NAT gateway per availability zone or VPC endpoints for ECR, S3, STS, CloudWatch, and other required services.

## Failure handling

- Two initial replicas and topology spreading reduce single-node and single-zone disruption.
- The PodDisruptionBudget keeps voluntary maintenance from removing every replica.
- Readiness probes prevent traffic from reaching unready containers.
- Rolling updates require the replacement pod to become ready before an old pod is removed.
- The HPA scales between two and eight replicas using CPU utilization.
- Argo CD detects and corrects configuration drift.

