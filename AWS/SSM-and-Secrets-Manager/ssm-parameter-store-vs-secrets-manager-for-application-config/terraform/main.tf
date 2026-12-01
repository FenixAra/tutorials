terraform {
  required_version = ">= 1.10"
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

data "aws_caller_identity" "current" {}
data "aws_region" "current" {}

locals {
  prefix = "/shorty/prod"
}

# Plain settings: free standard parameters.
resource "aws_ssm_parameter" "cache_ttl" {
  name  = "${local.prefix}/CACHE_TTL"
  type  = "String"
  value = "24h"
}

# No password in here: pgx fills it from PGPASSWORD.
resource "aws_ssm_parameter" "database_url" {
  name  = "${local.prefix}/DATABASE_URL"
  type  = "String"
  value = "postgres://shorty_app@shorty-prod.abc123xyz.ap-south-1.rds.amazonaws.com:5432/shorty?sslmode=require"
}

resource "aws_ssm_parameter" "base_url" {
  name  = "${local.prefix}/BASE_URL"
  type  = "String"
  value = "https://sho.example.com"
}

# A secret that never rotates by itself: SecureString, set by hand once.
resource "aws_ssm_parameter" "redis_url" {
  name             = "${local.prefix}/REDIS_URL"
  type             = "SecureString"
  value_wo         = "change-me"
  value_wo_version = 1
}

# The database password: Secrets Manager, so it can rotate.
resource "aws_secretsmanager_secret" "db" {
  name                    = "shorty/prod/db"
  recovery_window_in_days = 7
}

resource "aws_iam_role" "execution" {
  name = "shorty-task-execution"
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Service = "ecs-tasks.amazonaws.com" }
      Action    = "sts:AssumeRole"
    }]
  })
}

resource "aws_iam_role_policy_attachment" "execution_base" {
  role       = aws_iam_role.execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy"
}

resource "aws_iam_role_policy" "execution_secrets" {
  name = "read-shorty-config"
  role = aws_iam_role.execution.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect   = "Allow"
        Action   = ["ssm:GetParameters"]
        Resource = "arn:aws:ssm:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:parameter${local.prefix}/*"
      },
      {
        Effect   = "Allow"
        Action   = ["secretsmanager:GetSecretValue"]
        Resource = aws_secretsmanager_secret.db.arn
      }
    ]
  })
}

resource "aws_ecs_task_definition" "shorty" {
  family                   = "shorty"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = "256"
  memory                   = "512"
  execution_role_arn       = aws_iam_role.execution.arn

  container_definitions = jsonencode([{
    name         = "shorty"
    image        = "111122223333.dkr.ecr.ap-south-1.amazonaws.com/shorty:1.0.0"
    essential    = true
    portMappings = [{ containerPort = 8080 }]
    environment = [
      { name = "PORT", value = "8080" }
    ]
    secrets = [
      { name = "CACHE_TTL", valueFrom = aws_ssm_parameter.cache_ttl.arn },
      { name = "BASE_URL", valueFrom = aws_ssm_parameter.base_url.arn },
      { name = "REDIS_URL", valueFrom = aws_ssm_parameter.redis_url.arn },
      { name = "DATABASE_URL", valueFrom = aws_ssm_parameter.database_url.arn },
      { name = "PGPASSWORD", valueFrom = "${aws_secretsmanager_secret.db.arn}:password::" }
    ]
  }])
}
