# Troubleshooting

## Terraform cannot acquire the state lock

Check for another active Terraform run before taking action. The backend uses an S3 lock file. Do not remove a lock until you have confirmed that no operation is running and recorded why it is safe.

## EKS nodes do not become ready

- Confirm that private subnets route through the NAT gateway.
- Check the node IAM policy attachments and EC2 instance status checks.
- Confirm that the selected instance types are available for the chosen capacity type and availability zones.
- Review EKS node-group health issues in AWS and `/aws/eks/cloudcart-dev/cluster` logs.

## Argo CD reports an image pull error

- Verify the overlay contains the full ECR repository URL and an existing immutable tag.
- Confirm the node IAM role includes ECR read permissions.
- Check that the image architecture matches the worker node architecture.

## Ingress has no address

- Confirm that the AWS Load Balancer Controller is running and has its required AWS permissions.
- Check that public subnets contain `kubernetes.io/role/elb=1` tags.
- Review controller events and logs: `kubectl -n kube-system logs deployment/aws-load-balancer-controller`.

## HPA displays unknown metrics

Install Metrics Server, verify its API service is available, and confirm each pod has CPU requests configured.

