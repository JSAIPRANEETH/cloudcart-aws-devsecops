# Amazon EC2 deployment and V2 upgrade

This path runs CloudCart as one Docker container on an Amazon Linux 2023 EC2 instance. It is useful for a portfolio demo; the Terraform/EKS path remains the production-minded reference architecture.

## Required inbound rules

Use an EC2 security group with these inbound rules:

| Type | Port | Source |
|---|---:|---|
| HTTP | 80 | `0.0.0.0/0` |
| SSH | 22 | **My IP** (`YOUR_PUBLIC_IP/32`) |

Remove an `All traffic` rule from `0.0.0.0/0`. The application does not require port 8080 to be public because Docker maps public port 80 to container port 8080.

## First deployment

Run these commands in the EC2 Linux terminal:

```bash
sudo dnf update -y
sudo dnf install -y git docker
sudo systemctl enable --now docker

git clone https://github.com/JSAIPRANEETH/cloudcart-aws-devsecops.git
cd cloudcart-aws-devsecops

sudo docker build -t cloudcart:v2 ./app
sudo docker run -d \
  --name cloudcart \
  --restart unless-stopped \
  -e APP_VERSION=v2.0.0 \
  -e AWS_REGION=us-east-1 \
  -p 80:8080 \
  cloudcart:v2
```

For a public repository, GitHub does not ask for a username or password. For a private repository, use a personal access token or SSH key because GitHub does not accept account passwords for Git operations.

## Upgrade an existing V1 container safely

After uploading the V2 files to the same GitHub repository, connect to EC2 and run:

```bash
cd /root/cloudcart-aws-devsecops
git pull --ff-only
sudo docker build -t cloudcart:v2 ./app

sudo docker stop cloudcart
sudo docker rename cloudcart cloudcart-v1-backup

sudo docker run -d \
  --name cloudcart \
  --restart unless-stopped \
  -e APP_VERSION=v2.0.0 \
  -e AWS_REGION=us-east-1 \
  -p 80:8080 \
  cloudcart:v2
```

Verify the API and page from EC2:

```bash
curl --fail http://localhost/healthz
curl --fail http://localhost/api/products
curl --fail http://localhost/api/stats
sudo docker ps
sudo docker logs --tail 30 cloudcart
```

Then open `http://YOUR_EC2_PUBLIC_IP` in a browser. Use `http://`, not `https://`, until a domain and TLS certificate are configured.

After V2 is verified, the stopped V1 backup can be removed:

```bash
sudo docker rm cloudcart-v1-backup
```

## Roll back to V1

If V2 does not pass the health check, keep the V2 logs for troubleshooting and restore the stopped container:

```bash
sudo docker logs cloudcart
sudo docker rm -f cloudcart
sudo docker rename cloudcart-v1-backup cloudcart
sudo docker start cloudcart
curl --fail http://localhost/healthz
```

## Common checks

If local health checks pass but the browser cannot connect:

```bash
sudo ss -lntp '( sport = :80 )'
curl -v http://$(hostname -I | awk '{print $1}')/healthz
sudo systemctl is-active firewalld
```

Confirm that the subnet route table contains an active `0.0.0.0/0` route to an Internet Gateway and that the instance still has a public IPv4 address. An automatically assigned public IP can change after stopping and starting the instance; use an Elastic IP or DNS name when a stable address is required.
