# Deployment guide

## Prerequisites

- An AWS account intended for learning or development
- AWS CLI authenticated to that account
- Terraform 1.10+, `kubectl`, Helm 3, Docker, and Git
- A GitHub repository containing this project
- A public IP CIDR allowed to reach the EKS API, normally `YOUR_PUBLIC_IP/32`

Use short-lived AWS credentials locally. Do not commit credentials, `.tfvars`, backend files, or kubeconfig files.

## 1. Create the Terraform backend

```bash
cd infrastructure/bootstrap
cp terraform.tfvars.example terraform.tfvars
# Replace state_bucket_name with a globally unique name.
terraform init
terraform plan
terraform apply
```

The state bucket has versioning, encryption, public-access blocking, TLS-only access, and `prevent_destroy`. The environment backend uses Terraform's native S3 lock file.

## 2. Configure and apply the development environment

```bash
cd ../environments/dev
cp backend.hcl.example backend.hcl
cp terraform.tfvars.example terraform.tfvars
# Update the state bucket and your trusted /32 CIDR.
terraform init -backend-config=backend.hcl
terraform fmt -check -recursive ../..
terraform validate
terraform plan -out=tfplan
terraform apply tfplan
```

Do not use `0.0.0.0/0` for `cluster_public_access_cidrs`. If you select an explicit Kubernetes version, verify that Amazon EKS currently supports it.

## 3. Connect to EKS

```bash
export AWS_REGION=us-west-2
export CLUSTER_NAME=cloudcart-dev
./scripts/configure-kubectl.sh
```

## 4. Install platform add-ons

Install these components using their official documentation and pin versions before production use:

- AWS Load Balancer Controller with an IAM role for service accounts or EKS Pod Identity
- Metrics Server for the HorizontalPodAutoscaler
- Argo CD in the `argocd` namespace
- Optional: kube-prometheus-stack for the `ServiceMonitor`

After installing Argo CD, update `gitops/application.yaml` with your GitHub repository URL and apply it:

```bash
kubectl apply -f gitops/application.yaml
```

Before the first sync, replace `REPLACE_WITH_ECR_REPOSITORY_URL` in the selected overlay or allow the release workflow to update it.

## 5. Configure GitHub Actions

Create a GitHub environment named `dev` and require approval for it. Add these repository or environment variables:

| Variable | Example | Purpose |
|---|---|---|
| `AWS_REGION` | `us-west-2` | AWS API region |
| `AWS_ROLE_ARN` | `arn:aws:iam::123456789012:role/github-cloudcart` | OIDC role assumed by workflows |
| `ECR_REPOSITORY` | `cloudcart-dev/cloudcart` | ECR repository name, not full URL |
| `TF_STATE_BUCKET` | `my-cloudcart-state-123456789012` | Terraform state bucket |

Restrict the IAM role trust policy to this repository, branch or GitHub environment. Grant the release job only ECR write access. If you use one role for the learning environment, document that tradeoff and split it before production.

## Verification

```bash
kubectl -n cloudcart get deploy,pod,svc,ingress,hpa,pdb
kubectl -n cloudcart rollout status deployment/cloudcart
kubectl -n cloudcart port-forward service/cloudcart 8080:80
curl --fail http://localhost:8080/healthz
curl --fail http://localhost:8080/api/products
```

## Cost and cleanup

EKS, EC2 worker nodes, NAT Gateway, load balancers, public IPv4 addresses, CloudWatch logs, and data transfer can incur charges. Review AWS pricing and the Terraform plan before applying.

Remove Kubernetes-created load balancers before destroying infrastructure:

```bash
kubectl delete -f gitops/application.yaml
kubectl -n cloudcart delete ingress cloudcart --ignore-not-found
terraform -chdir=infrastructure/environments/dev destroy
```

Confirm in the AWS console that load balancers and related target groups are gone. The backend state bucket is intentionally protected and must be retained or removed separately after preserving any state you need.
