variable "aws_region" {
  description = "AWS region used by the development platform."
  type        = string
  default     = "us-west-2"
}

variable "project_name" {
  description = "Short lowercase project identifier."
  type        = string
  default     = "cloudcart"
}

variable "environment" {
  description = "Deployment environment."
  type        = string
  default     = "dev"
}

variable "availability_zones" {
  description = "Availability zones used by the VPC."
  type        = list(string)
  default     = ["us-west-2a", "us-west-2b"]
}

variable "vpc_cidr" {
  type    = string
  default = "10.20.0.0/16"
}

variable "public_subnet_cidrs" {
  type    = list(string)
  default = ["10.20.0.0/24", "10.20.1.0/24"]
}

variable "private_subnet_cidrs" {
  type    = list(string)
  default = ["10.20.10.0/24", "10.20.11.0/24"]
}

variable "kubernetes_version" {
  description = "Optional supported EKS Kubernetes version. Null uses the AWS default."
  type        = string
  default     = null
  nullable    = true
}

variable "cluster_public_access_cidrs" {
  description = "Trusted CIDRs that can reach the EKS public API. Use your current public IP with /32."
  type        = list(string)
}

variable "node_instance_types" {
  type    = list(string)
  default = ["t3.medium", "t3a.medium"]
}

variable "node_capacity_type" {
  type    = string
  default = "SPOT"
}

