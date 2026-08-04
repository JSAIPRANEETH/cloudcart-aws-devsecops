variable "name" {
  description = "ECR repository name."
  type        = string
}

variable "image_retention_count" {
  description = "Number of tagged release images to retain."
  type        = number
  default     = 20
}

variable "tags" {
  description = "Additional resource tags."
  type        = map(string)
  default     = {}
}

