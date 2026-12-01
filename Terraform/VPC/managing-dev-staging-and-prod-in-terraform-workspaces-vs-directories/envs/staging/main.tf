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

module "vpc" {
  source = "../../modules/vpc"

  name               = "shorty-staging"
  cidr_block         = "10.20.0.0/16"
  azs                = ["ap-south-1a", "ap-south-1b"]
  enable_nat_gateway = false

  tags = {
    Project     = "shorty"
    Environment = "staging"
  }
}

output "vpc_id" {
  value = module.vpc.vpc_id
}
