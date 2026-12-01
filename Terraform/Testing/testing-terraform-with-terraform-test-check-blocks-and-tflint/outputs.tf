output "bucket" {
  description = "Bucket name"
  value       = aws_s3_bucket.this.bucket
}

output "arn" {
  description = "Bucket ARN"
  value       = aws_s3_bucket.this.arn

  precondition {
    condition     = startswith(aws_s3_bucket.this.arn, "arn:aws:s3:::")
    error_message = "unexpected bucket ARN format."
  }
}
