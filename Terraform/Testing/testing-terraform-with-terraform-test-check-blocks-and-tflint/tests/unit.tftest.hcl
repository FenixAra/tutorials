mock_provider "aws" {
  mock_data "aws_region" {
    defaults = {
      region = "ap-south-1"
    }
  }

  mock_resource "aws_s3_bucket" {
    defaults = {
      arn = "arn:aws:s3:::mock-bucket"
    }
  }

  mock_data "aws_s3_bucket" {
    defaults = {
      bucket_region = "ap-south-1"
    }
  }
}

variables {
  name        = "shorty-backups"
  environment = "dev"
}

run "names_bucket_after_environment" {
  assert {
    condition     = aws_s3_bucket.this.bucket == "shorty-backups-dev"
    error_message = "bucket name should be <name>-<environment>"
  }

  assert {
    condition     = aws_s3_bucket.this.force_destroy
    error_message = "dev buckets should be easy to delete"
  }
}

run "prod_is_never_force_destroyed" {
  variables {
    environment = "prod"
  }

  assert {
    condition     = aws_s3_bucket.this.force_destroy == false
    error_message = "prod bucket must not have force_destroy"
  }
}

run "rejects_uppercase_name" {
  command = plan

  variables {
    name = "Shorty"
  }

  expect_failures = [var.name]
}

run "prod_needs_30_days_of_versions" {
  command = plan

  variables {
    environment     = "prod"
    noncurrent_days = 7
  }

  expect_failures = [aws_s3_bucket_lifecycle_configuration.this]
}

run "apply_with_mocks" {
  # runs share state by default; a new key gives this run an empty state
  state_key = "fresh"

  override_resource {
    target = aws_s3_bucket.this
    values = {
      arn = "arn:aws:s3:::shorty-backups-dev"
    }
  }

  override_data {
    target = data.aws_s3_bucket.this
    values = {
      bucket_region = "ap-south-1"
    }
  }

  assert {
    condition     = output.arn == "arn:aws:s3:::shorty-backups-dev"
    error_message = "arn output should come from the bucket"
  }

  assert {
    condition     = aws_s3_bucket_public_access_block.this.restrict_public_buckets
    error_message = "public access must be blocked"
  }
}

run "check_warns_on_wrong_region" {
  override_data {
    target = data.aws_s3_bucket.this
    values = {
      bucket_region = "us-east-1"
    }
  }

  expect_failures = [check.bucket_in_provider_region]
}
