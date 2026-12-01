terraform {
  required_version = ">= 1.11"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }

  backend "s3" {
    bucket       = "tfstate-111122223333-ap-south-1"
    key          = "shorty/network.tfstate"
    region       = "ap-south-1"
    encrypt      = true
    use_lockfile = true
  }
}

provider "aws" {
  region = "ap-south-1"
}

locals {
  settings = {
    dev = {
      cidr_block = "10.10.0.0/16"
      azs        = ["ap-south-1a"]
      nat        = false
    }
    staging = {
      cidr_block = "10.20.0.0/16"
      azs        = ["ap-south-1a", "ap-south-1b"]
      nat        = false
    }
    prod = {
      cidr_block = "10.30.0.0/16"
      azs        = ["ap-south-1a", "ap-south-1b", "ap-south-1c"]
      nat        = true
    }
  }

  # Falls back to dev values so "terraform validate" works in the
  # default workspace. The guard below stops a real plan there.
  env = lookup(local.settings, terraform.workspace, local.settings["dev"])
}

resource "terraform_data" "workspace_guard" {
  lifecycle {
    precondition {
      condition     = contains(keys(local.settings), terraform.workspace)
      error_message = "Select a workspace first: terraform workspace select dev (or staging, prod)."
    }
  }
}

module "vpc" {
  source = "../modules/vpc"

  name               = "shorty-${terraform.workspace}"
  cidr_block         = local.env.cidr_block
  azs                = local.env.azs
  enable_nat_gateway = local.env.nat

  tags = {
    Project     = "shorty"
    Environment = terraform.workspace
  }
}

output "vpc_id" {
  value = module.vpc.vpc_id
}
