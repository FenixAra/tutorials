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

  name       = "sandbox"
  cidr_block = "10.99.0.0/16"
  azs        = ["ap-south-1a"]

  tags = {
    Project = "sandbox"
  }
}

output "public_subnet_ids" {
  value = module.vpc.public_subnet_ids
}
