locals {
  name = "${var.project_name}-${var.environment}"
  common_tags = {
    Project     = var.project_name
    Environment = var.environment
    ManagedBy   = "terraform"
    Repository  = "cloudcart-aws-devsecops"
  }
}

module "network" {
  source = "../../modules/network"

  name                 = local.name
  cluster_name         = local.name
  vpc_cidr             = var.vpc_cidr
  availability_zones   = var.availability_zones
  public_subnet_cidrs  = var.public_subnet_cidrs
  private_subnet_cidrs = var.private_subnet_cidrs
  tags                  = local.common_tags
}

module "eks" {
  source = "../../modules/eks"

  cluster_name           = local.name
  kubernetes_version     = var.kubernetes_version
  subnet_ids             = module.network.private_subnet_ids
  public_access_cidrs    = var.cluster_public_access_cidrs
  instance_types         = var.node_instance_types
  capacity_type          = var.node_capacity_type
  node_min_size          = 1
  node_desired_size      = 2
  node_max_size          = 4
  tags                    = local.common_tags
}

module "ecr" {
  source = "../../modules/ecr"

  name = "${local.name}/cloudcart"
  tags = local.common_tags
}

