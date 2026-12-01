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

# From the ECS-2 setup.
variable "vpc_id" { type = string }
variable "private_subnet_ids" { type = list(string) }
variable "task_security_group_id" { type = string }
variable "https_listener_arn" { type = string }
variable "task_definition_arn" { type = string }
variable "smoke_hook_lambda_arn" { type = string }
variable "alb_arn_suffix" { type = string } # app/my-alb/0123456789abcdef

# ---------- two target groups: blue and green ----------

resource "aws_lb_target_group" "shorty" {
  for_each    = toset(["blue", "green"])
  name        = "shorty-${each.key}"
  port        = 8080
  protocol    = "HTTP"
  target_type = "ip"
  vpc_id      = var.vpc_id

  deregistration_delay = 15

  health_check {
    path                = "/readyz"
    matcher             = "200"
    interval            = 10
    healthy_threshold   = 2
    unhealthy_threshold = 2
  }
}

# ---------- listener rules: ECS flips the weights on these ----------

resource "aws_lb_listener_rule" "production" {
  listener_arn = var.https_listener_arn
  priority     = 100

  action {
    type = "forward"
    forward {
      target_group {
        arn    = aws_lb_target_group.shorty["blue"].arn
        weight = 1
      }
      target_group {
        arn    = aws_lb_target_group.shorty["green"].arn
        weight = 0
      }
    }
  }

  condition {
    path_pattern {
      values = ["/*"]
    }
  }

  lifecycle {
    ignore_changes = [action] # ECS owns the weights after the first deploy
  }
}

# Requests with X-Shorty-Test: green reach the new revision before customers do.
resource "aws_lb_listener_rule" "test" {
  listener_arn = var.https_listener_arn
  priority     = 10

  action {
    type = "forward"
    forward {
      target_group {
        arn    = aws_lb_target_group.shorty["blue"].arn
        weight = 1
      }
      target_group {
        arn    = aws_lb_target_group.shorty["green"].arn
        weight = 0
      }
    }
  }

  condition {
    http_header {
      http_header_name = "X-Shorty-Test"
      values           = ["green"]
    }
  }

  lifecycle {
    ignore_changes = [action]
  }
}

# ---------- roles ECS uses for the deployment ----------

data "aws_iam_policy_document" "ecs_trust" {
  statement {
    actions = ["sts:AssumeRole"]
    principals {
      type        = "Service"
      identifiers = ["ecs.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "ecs_infra_lb" {
  name               = "shorty-ecs-infra-lb"
  assume_role_policy = data.aws_iam_policy_document.ecs_trust.json
}

resource "aws_iam_role_policy_attachment" "ecs_infra_lb" {
  role       = aws_iam_role.ecs_infra_lb.name
  policy_arn = "arn:aws:iam::aws:policy/AmazonECSInfrastructureRolePolicyForLoadBalancers"
}

resource "aws_iam_role" "ecs_hooks" {
  name               = "shorty-ecs-hooks"
  assume_role_policy = data.aws_iam_policy_document.ecs_trust.json
}

resource "aws_iam_role_policy" "ecs_hooks" {
  name = "invoke-smoke-hook"
  role = aws_iam_role.ecs_hooks.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect   = "Allow"
      Action   = "lambda:InvokeFunction"
      Resource = var.smoke_hook_lambda_arn
    }]
  })
}

# ---------- rollback alarm: 5xx from any target behind the ALB ----------
# Not per target group: blue and green swap roles on every deployment.

resource "aws_cloudwatch_metric_alarm" "shorty_5xx" {
  alarm_name          = "shorty-5xx"
  namespace           = "AWS/ApplicationELB"
  metric_name         = "HTTPCode_Target_5XX_Count"
  statistic           = "Sum"
  period              = 60
  evaluation_periods  = 2
  threshold           = 10
  comparison_operator = "GreaterThanThreshold"
  treat_missing_data  = "notBreaching"
  dimensions = {
    LoadBalancer = var.alb_arn_suffix
  }
}

# ---------- the service ----------

resource "aws_ecs_service" "shorty" {
  name            = "shorty"
  cluster         = "shorty"
  task_definition = var.task_definition_arn
  desired_count   = 2
  launch_type     = "FARGATE"

  deployment_controller {
    type = "ECS"
  }

  deployment_minimum_healthy_percent = 100
  deployment_maximum_percent         = 200

  deployment_configuration {
    strategy             = "BLUE_GREEN"
    bake_time_in_minutes = 10

    lifecycle_hook {
      hook_target_arn  = var.smoke_hook_lambda_arn
      role_arn         = aws_iam_role.ecs_hooks.arn
      lifecycle_stages = ["POST_TEST_TRAFFIC_SHIFT"]
    }
  }

  deployment_circuit_breaker {
    enable   = true
    rollback = true
  }

  alarms {
    enable      = true
    rollback    = true
    alarm_names = [aws_cloudwatch_metric_alarm.shorty_5xx.alarm_name]
  }

  load_balancer {
    target_group_arn = aws_lb_target_group.shorty["blue"].arn
    container_name   = "shorty"
    container_port   = 8080

    advanced_configuration {
      alternate_target_group_arn = aws_lb_target_group.shorty["green"].arn
      production_listener_rule   = aws_lb_listener_rule.production.arn
      test_listener_rule         = aws_lb_listener_rule.test.arn
      role_arn                   = aws_iam_role.ecs_infra_lb.arn
    }
  }

  network_configuration {
    subnets         = var.private_subnet_ids
    security_groups = [var.task_security_group_id]
  }

  lifecycle {
    ignore_changes = [desired_count]
  }
}
