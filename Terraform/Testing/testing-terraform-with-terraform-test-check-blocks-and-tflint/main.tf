data "aws_region" "current" {}

locals {
  bucket_name = "${var.name}-${var.environment}"
}

resource "aws_s3_bucket" "this" {
  bucket        = local.bucket_name
  force_destroy = var.environment != "prod"

  tags = {
    Environment = var.environment
    ManagedBy   = "terraform"
  }
}

resource "aws_s3_bucket_versioning" "this" {
  bucket = aws_s3_bucket.this.id

  versioning_configuration {
    status = "Enabled"
  }
}

resource "aws_s3_bucket_public_access_block" "this" {
  bucket                  = aws_s3_bucket.this.id
  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_s3_bucket_lifecycle_configuration" "this" {
  bucket = aws_s3_bucket.this.id

  rule {
    id     = "expire-old-versions"
    status = "Enabled"

    filter {}

    noncurrent_version_expiration {
      noncurrent_days = var.noncurrent_days
    }
  }

  lifecycle {
    precondition {
      condition     = var.environment != "prod" || var.noncurrent_days >= 30
      error_message = "prod buckets must keep old versions for at least 30 days."
    }
  }

  depends_on = [aws_s3_bucket_versioning.this]
}

check "bucket_in_provider_region" {
  data "aws_s3_bucket" "this" {
    bucket = aws_s3_bucket.this.bucket
  }

  assert {
    condition     = data.aws_s3_bucket.this.bucket_region == data.aws_region.current.region
    error_message = "bucket ${aws_s3_bucket.this.bucket} is in ${data.aws_s3_bucket.this.bucket_region}, expected ${data.aws_region.current.region}."
  }
}
