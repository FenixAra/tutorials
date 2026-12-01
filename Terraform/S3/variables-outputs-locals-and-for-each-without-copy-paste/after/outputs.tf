output "bucket_names" {
  description = "Bucket name for each key in var.buckets."
  value       = { for name, b in aws_s3_bucket.this : name => b.bucket }
}

output "bucket_arns" {
  value = [for b in aws_s3_bucket.this : b.arn]
}
