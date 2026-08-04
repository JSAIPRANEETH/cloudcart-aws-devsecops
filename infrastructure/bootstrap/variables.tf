variable "aws_region" {
  description = "AWS region that stores Terraform state."
  type        = string
  default     = "us-west-2"
}

variable "state_bucket_name" {
  description = "Globally unique S3 bucket name for Terraform state."
  type        = string
}

variable "tags" {
  description = "Tags applied to state resources."
  type        = map(string)
  default = {
    Project   = "cloudcart"
    ManagedBy = "terraform"
  }
}

