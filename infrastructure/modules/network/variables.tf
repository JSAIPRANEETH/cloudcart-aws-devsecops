variable "name" {
  description = "Name prefix used for network resources."
  type        = string
}

variable "vpc_cidr" {
  description = "CIDR block for the VPC."
  type        = string
}

variable "availability_zones" {
  description = "Availability zones used by the VPC."
  type        = list(string)
}

variable "public_subnet_cidrs" {
  description = "Public subnet CIDRs in availability-zone order."
  type        = list(string)
}

variable "private_subnet_cidrs" {
  description = "Private subnet CIDRs in availability-zone order."
  type        = list(string)
}

variable "cluster_name" {
  description = "EKS cluster name used in subnet discovery tags."
  type        = string
}

variable "tags" {
  description = "Additional resource tags."
  type        = map(string)
  default     = {}
}

