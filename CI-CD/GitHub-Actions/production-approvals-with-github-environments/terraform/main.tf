terraform {
  required_version = ">= 1.10"
  required_providers {
    github = {
      source  = "integrations/github"
      version = "~> 6.13"
    }
  }
}

# Token comes from GITHUB_TOKEN in the environment (repo admin).
provider "github" {
  owner = "fenixara"
}

variable "repository" {
  type    = string
  default = "shorty"
}

data "github_user" "approver" {
  username = "fenixara"
}

resource "github_repository_environment" "staging" {
  repository  = var.repository
  environment = "staging"

  deployment_branch_policy {
    protected_branches     = true
    custom_branch_policies = false
  }
}

resource "github_repository_environment" "production" {
  repository          = var.repository
  environment         = "production"
  wait_timer          = 10
  prevent_self_review = true
  can_admins_bypass   = false

  reviewers {
    users = [data.github_user.approver.id]
  }

  deployment_branch_policy {
    protected_branches     = false
    custom_branch_policies = true
  }
}

resource "github_repository_environment_deployment_policy" "production_main" {
  repository     = var.repository
  environment    = github_repository_environment.production.environment
  branch_pattern = "main"
}

locals {
  env_vars = {
    staging = {
      AWS_REGION          = "ap-south-1"
      AWS_DEPLOY_ROLE_ARN = "arn:aws:iam::111122223333:role/shorty-deploy-staging"
      ECS_CLUSTER         = "shorty-staging"
      ECS_SERVICE         = "shorty"
      ECR_REPOSITORY      = "111122223333.dkr.ecr.ap-south-1.amazonaws.com/shorty"
      SHORTY_BASE_URL     = "https://staging.sho.example.com"
    }
    production = {
      AWS_REGION          = "ap-south-1"
      AWS_DEPLOY_ROLE_ARN = "arn:aws:iam::111122223333:role/shorty-deploy-production"
      ECS_CLUSTER         = "shorty-production"
      ECS_SERVICE         = "shorty"
      ECR_REPOSITORY      = "111122223333.dkr.ecr.ap-south-1.amazonaws.com/shorty"
      SHORTY_BASE_URL     = "https://sho.example.com"
    }
  }

  env_var_list = merge([
    for env, vars in local.env_vars : {
      for name, value in vars : "${env}/${name}" => { env = env, name = name, value = value }
    }
  ]...)

  environments = {
    staging    = github_repository_environment.staging.environment
    production = github_repository_environment.production.environment
  }
}

resource "github_actions_environment_variable" "this" {
  for_each = local.env_var_list

  repository    = var.repository
  environment   = local.environments[each.value.env]
  variable_name = each.value.name
  value         = each.value.value
}
