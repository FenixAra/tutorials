terraform {
  required_version = ">= 1.11"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }
}

provider "aws" {
  region = "ap-south-1"
}

resource "aws_s3_bucket" "logs" {
  bucket = "shorty-dev-logs-111122223333"
  tags = {
    Project     = "shorty"
    Environment = "dev"
  }
}

resource "aws_s3_bucket" "uploads" {
  bucket = "shorty-dev-uploads-111122223333"
  tags = {
    Project     = "shorty"
    Environment = "dev"
  }
}

resource "aws_s3_bucket" "backups" {
  bucket = "shorty-dev-backups-111122223333"
  tags = {
    Project     = "shorty"
    Environment = "dev"
  }
}

resource "aws_s3_bucket_versioning" "backups" {
  bucket = aws_s3_bucket.backups.id
  versioning_configuration {
    status = "Enabled"
  }
}
