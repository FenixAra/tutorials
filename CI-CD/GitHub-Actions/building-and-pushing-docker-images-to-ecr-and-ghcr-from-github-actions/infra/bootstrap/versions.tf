terraform {
  required_version = ">= 1.10"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }

  # Applied by hand from a laptop, once. State in S3 with native locking.
  backend "s3" {
    bucket       = "shorty-tfstate-111122223333"
    key          = "bootstrap/terraform.tfstate"
    region       = "ap-south-1"
    use_lockfile = true
  }
}

provider "aws" {
  region = var.region

  default_tags {
    tags = {
      app        = "shorty"
      managed_by = "terraform"
    }
  }
}
