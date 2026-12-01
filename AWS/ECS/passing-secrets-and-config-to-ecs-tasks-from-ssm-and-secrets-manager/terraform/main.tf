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

variable "vpc_id" { type = string }
variable "private_subnet_ids" { type = list(string) }
variable "task_security_group_id" { type = string }
variable "execution_role_name" { type = string }
variable "task_role_arn" { type = string }

data "aws_region" "current" {}
data "aws_caller_identity" "current" {}

locals {
  prefix  = "/shorty/prod"
  account = data.aws_caller_identity.current.account_id
  region  = data.aws_region.current.region
}

# ---------- the values ----------

resource "aws_ssm_parameter" "base_url" {
  name  = "${local.prefix}/BASE_URL"
  type  = "String"
  value = "https://sho.example.com"
}

resource "aws_ssm_parameter" "database_url" {
  name  = "${local.prefix}/DATABASE_URL"
  type  = "String"
  value = "postgres://shorty_app@shorty-prod.abc123xyz.ap-south-1.rds.amazonaws.com:5432/shorty?sslmode=require"
}

resource "aws_ssm_parameter" "redis_url" {
  name             = "${local.prefix}/REDIS_URL"
  type             = "SecureString"
  value_wo         = "change-me"
  value_wo_version = 1
}

resource "aws_secretsmanager_secret" "db" {
  name                    = "shorty/prod/db"
  recovery_window_in_days = 7
}

# ---------- the task definition ----------

resource "aws_cloudwatch_log_group" "shorty" {
  name              = "/ecs/shorty"
  retention_in_days = 14
}

data "aws_iam_role" "execution" {
  name = var.execution_role_name
}

resource "aws_ecs_task_definition" "shorty" {
  family                   = "shorty"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = "256"
  memory                   = "512"
  execution_role_arn       = data.aws_iam_role.execution.arn
  task_role_arn            = var.task_role_arn

  container_definitions = jsonencode([{
    name         = "shorty"
    image        = "111122223333.dkr.ecr.ap-south-1.amazonaws.com/shorty:1.0.0"
    essential    = true
    portMappings = [{ containerPort = 8080 }]

    # plain, non-secret, changes with the code
    environment = [
      { name = "PORT", value = "8080" },
      { name = "LOG_LEVEL", value = "info" },
      { name = "CACHE_TTL", value = "24h" }
    ]

    # read by ECS at task start, using the EXECUTION role
    secrets = [
      { name = "BASE_URL", valueFrom = aws_ssm_parameter.base_url.arn },
      { name = "DATABASE_URL", valueFrom = aws_ssm_parameter.database_url.arn },
      { name = "REDIS_URL", valueFrom = aws_ssm_parameter.redis_url.arn },
      { name = "PGPASSWORD", valueFrom = "${aws_secretsmanager_secret.db.arn}:password::" }
    ]

    logConfiguration = {
      logDriver = "awslogs"
      options = {
        awslogs-group         = aws_cloudwatch_log_group.shorty.name
        awslogs-region        = local.region
        awslogs-stream-prefix = "shorty"
      }
    }
  }])
}

# ---------- execution role permissions ----------

resource "aws_iam_role_policy" "execution_config" {
  name = "read-shorty-config"
  role = data.aws_iam_role.execution.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect   = "Allow"
        Action   = ["ssm:GetParameters"]
        Resource = "arn:aws:ssm:${local.region}:${local.account}:parameter${local.prefix}/*"
      },
      {
        Effect   = "Allow"
        Action   = ["secretsmanager:GetSecretValue"]
        Resource = aws_secretsmanager_secret.db.arn
      }
    ]
  })
}

# ---------- private subnets without NAT: interface endpoints ----------

resource "aws_security_group" "endpoints" {
  name   = "shorty-endpoints"
  vpc_id = var.vpc_id
}

resource "aws_vpc_security_group_ingress_rule" "endpoints_https" {
  security_group_id            = aws_security_group.endpoints.id
  referenced_security_group_id = var.task_security_group_id
  ip_protocol                  = "tcp"
  from_port                    = 443
  to_port                      = 443
}

resource "aws_vpc_endpoint" "interface" {
  for_each            = toset(["ssm", "secretsmanager"])
  vpc_id              = var.vpc_id
  service_name        = "com.amazonaws.${local.region}.${each.key}"
  vpc_endpoint_type   = "Interface"
  subnet_ids          = var.private_subnet_ids
  security_group_ids  = [aws_security_group.endpoints.id]
  private_dns_enabled = true
}
