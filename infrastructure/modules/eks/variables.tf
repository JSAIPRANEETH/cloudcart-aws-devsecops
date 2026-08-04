variable "cluster_name" {
  description = "EKS cluster name."
  type        = string
}

variable "kubernetes_version" {
  description = "Optional EKS Kubernetes version. Null lets AWS select its current default."
  type        = string
  default     = null
  nullable    = true
}

variable "subnet_ids" {
  description = "Private subnet IDs used by the control plane and nodes."
  type        = list(string)
}

variable "endpoint_public_access" {
  description = "Whether the Kubernetes API is reachable from approved public CIDRs."
  type        = bool
  default     = true
}

variable "public_access_cidrs" {
  description = "CIDRs permitted to reach the public Kubernetes API endpoint."
  type        = list(string)
}

variable "instance_types" {
  description = "EC2 instance types available to the managed node group."
  type        = list(string)
  default     = ["t3.medium"]
}

variable "capacity_type" {
  description = "Managed node group capacity type: ON_DEMAND or SPOT."
  type        = string
  default     = "SPOT"

  validation {
    condition     = contains(["ON_DEMAND", "SPOT"], var.capacity_type)
    error_message = "capacity_type must be ON_DEMAND or SPOT."
  }
}

variable "node_min_size" {
  type    = number
  default = 1
}

variable "node_desired_size" {
  type    = number
  default = 2
}

variable "node_max_size" {
  type    = number
  default = 4
}

variable "tags" {
  description = "Additional resource tags."
  type        = map(string)
  default     = {}
}

