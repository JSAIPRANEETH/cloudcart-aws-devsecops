output "state_bucket_name" {
  description = "S3 bucket used by the environment backend."
  value       = aws_s3_bucket.state.id
}

