# Security design

## Implemented controls

| Area | Control |
|---|---|
| CI identity | GitHub OIDC and short-lived AWS credentials; no access keys in the repository |
| Supply chain | Immutable SHA image tags, container provenance, SBOM generation, and Trivy scans |
| Registry | ECR encryption, push scanning, immutable tags, and lifecycle cleanup |
| EKS | KMS envelope encryption for secrets and all control-plane log categories enabled |
| Nodes | Private subnets, encrypted root volumes, IMDSv2 required, and managed node groups |
| Pods | Non-root UID, restricted Pod Security, read-only root filesystem, no capabilities, no privilege escalation |
| Availability | Probes, resource requests and limits, HPA, PDB, graceful shutdown, and topology spreading |
| Network | ClusterIP service, ALB ingress, restricted EKS API CIDRs, and application network policy |
| State | Encrypted, versioned, TLS-only private S3 bucket with native state locking |
| Browser | Restrictive Content Security Policy, clickjacking protection, MIME sniffing protection, and limited browser permissions |
| Checkout | Catalog prices and totals recalculated server-side; bounded requests, strict JSON decoding, and no payment collection or persistence |

## Production gaps

Before using the design for a real workload:

- Replace the demo catalog with a data store and use Secrets Manager or Parameter Store through workload identity.
- Restrict the GitHub IAM role to exact repositories, environments, branches, and required AWS actions.
- Enable VPC endpoints and one-NAT-per-AZ resilience or remove NAT dependencies entirely.
- Add TLS with ACM, Route 53 records, AWS WAF, and strict ingress security groups.
- Install and test a network-policy implementation supported by the selected EKS networking setup.
- Add admission policies for signed images, approved registries, resource limits, and required labels.
- Forward audit and application logs to a protected central account with alerting and retention policies.
- Add restore tests, game days, SLOs, alerts, and a documented incident response process.

## Reporting vulnerabilities

Do not open a public issue containing credentials or exploitable details. Rotate exposed credentials immediately, preserve relevant audit logs, and report the issue privately to the repository maintainer.
