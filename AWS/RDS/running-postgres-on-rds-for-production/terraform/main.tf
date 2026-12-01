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
  region = var.region
}

variable "region" {
  type    = string
  default = "ap-south-1"
}

variable "vpc_id" {
  type = string
}

variable "private_subnet_ids" {
  type        = list(string)
  description = "Private subnets in at least two AZs"
}

variable "app_security_group_id" {
  type        = string
  description = "Security group of the ECS tasks / EC2 instances that talk to the database"
}

variable "instance_class" {
  type    = string
  default = "db.t4g.medium"
}

data "aws_caller_identity" "current" {}

resource "aws_db_subnet_group" "shorty" {
  name       = "shorty-db"
  subnet_ids = var.private_subnet_ids
}

resource "aws_security_group" "db" {
  name        = "shorty-db"
  description = "Postgres for shorty, only from the app"
  vpc_id      = var.vpc_id
}

resource "aws_vpc_security_group_ingress_rule" "db_from_app" {
  security_group_id            = aws_security_group.db.id
  referenced_security_group_id = var.app_security_group_id
  ip_protocol                  = "tcp"
  from_port                    = 5432
  to_port                      = 5432
  description                  = "Postgres from the app"
}

resource "aws_db_parameter_group" "shorty" {
  name   = "shorty-postgres18"
  family = "postgres18"

  parameter {
    name  = "rds.force_ssl"
    value = "1"
  }
  parameter {
    name  = "log_min_duration_statement"
    value = "500"
  }
  parameter {
    name  = "log_lock_waits"
    value = "1"
  }
  parameter {
    name  = "idle_in_transaction_session_timeout"
    value = "60000"
  }
  parameter {
    name         = "shared_preload_libraries"
    value        = "pg_stat_statements,auto_explain"
    apply_method = "pending-reboot"
  }
  parameter {
    name  = "auto_explain.log_min_duration"
    value = "2000"
  }

  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_db_instance" "shorty" {
  identifier     = "shorty-prod"
  engine         = "postgres"
  engine_version = "18"
  instance_class = var.instance_class

  allocated_storage     = 50
  max_allocated_storage = 200
  storage_type          = "gp3"
  storage_encrypted     = true

  db_name                             = "shorty"
  username                            = "shorty_admin"
  manage_master_user_password         = true
  iam_database_authentication_enabled = true

  db_subnet_group_name   = aws_db_subnet_group.shorty.name
  vpc_security_group_ids = [aws_security_group.db.id]
  publicly_accessible    = false
  multi_az               = true
  parameter_group_name   = aws_db_parameter_group.shorty.name
  ca_cert_identifier     = "rds-ca-rsa2048-g1"

  backup_retention_period  = 14
  backup_window            = "19:00-19:30"
  maintenance_window       = "sun:20:00-sun:21:00"
  copy_tags_to_snapshot    = true
  delete_automated_backups = false

  auto_minor_version_upgrade = true
  apply_immediately          = false

  database_insights_mode          = "standard"
  enabled_cloudwatch_logs_exports = ["postgresql"]

  deletion_protection       = true
  skip_final_snapshot       = false
  final_snapshot_identifier = "shorty-prod-final"
}

resource "aws_db_instance" "shorty_replica" {
  identifier          = "shorty-prod-replica"
  replicate_source_db = aws_db_instance.shorty.identifier
  instance_class      = var.instance_class
  storage_encrypted   = true

  vpc_security_group_ids = [aws_security_group.db.id]
  parameter_group_name   = aws_db_parameter_group.shorty.name
  publicly_accessible    = false
  multi_az               = false

  backup_retention_period = 0
  skip_final_snapshot     = true
}

# The app's role may log in as the database user shorty_app with an IAM token.
data "aws_iam_policy_document" "rds_connect" {
  statement {
    actions = ["rds-db:connect"]
    resources = [
      "arn:aws:rds-db:${var.region}:${data.aws_caller_identity.current.account_id}:dbuser:${aws_db_instance.shorty.resource_id}/shorty_app",
    ]
  }
}

resource "aws_iam_policy" "rds_connect" {
  name   = "shorty-rds-connect"
  policy = data.aws_iam_policy_document.rds_connect.json
}

output "endpoint" {
  value = aws_db_instance.shorty.address
}

output "replica_endpoint" {
  value = aws_db_instance.shorty_replica.address
}

output "master_secret_arn" {
  value = aws_db_instance.shorty.master_user_secret[0].secret_arn
}
