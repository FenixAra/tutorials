# The older way, for comparison: Cloud Map DNS service discovery.
# Only checked with terraform validate. Variables stand in for the app stack.

terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }
}

variable "vpc_id" { type = string }
variable "cluster_id" { type = string }
variable "redis_task_definition_arn" { type = string }
variable "subnets" { type = list(string) }
variable "redis_security_group" { type = string }

resource "aws_service_discovery_private_dns_namespace" "internal" {
  name = "shorty.internal"
  vpc  = var.vpc_id
}

resource "aws_service_discovery_service" "redis" {
  name = "redis"

  dns_config {
    namespace_id   = aws_service_discovery_private_dns_namespace.internal.id
    routing_policy = "MULTIVALUE"
    dns_records {
      type = "A"
      ttl  = 10
    }
  }

  health_check_custom_config {}
}

resource "aws_ecs_service" "redis" {
  name            = "redis"
  cluster         = var.cluster_id
  task_definition = var.redis_task_definition_arn
  desired_count   = 1
  launch_type     = "FARGATE"

  network_configuration {
    subnets         = var.subnets
    security_groups = [var.redis_security_group]
  }

  # Each task's IP becomes an A record: redis.shorty.internal
  service_registries {
    registry_arn = aws_service_discovery_service.redis.arn
  }
}
