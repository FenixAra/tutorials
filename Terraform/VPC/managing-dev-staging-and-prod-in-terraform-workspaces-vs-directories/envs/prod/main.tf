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

  name               = "shorty-prod"
  cidr_block         = "10.30.0.0/16"
  azs                = ["ap-south-1a", "ap-south-1b", "ap-south-1c"]
  enable_nat_gateway = true

  tags = {
    Project     = "shorty"
    Environment = "prod"
  }
}

output "vpc_id" {
  value = module.vpc.vpc_id
}
