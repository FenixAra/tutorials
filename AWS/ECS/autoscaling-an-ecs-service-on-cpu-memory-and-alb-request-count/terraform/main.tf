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

# From the ECS-2 setup: cluster, service, ALB and target group.
variable "cluster_name" {
  type    = string
  default = "shorty"
}

variable "service_name" {
  type    = string
  default = "shorty"
}

variable "alb_arn" { type = string }
variable "target_group_arn" { type = string }

data "aws_lb" "main" {
  arn = var.alb_arn
}

data "aws_lb_target_group" "shorty" {
  arn = var.target_group_arn
}

resource "aws_appautoscaling_target" "shorty" {
  service_namespace  = "ecs"
  resource_id        = "service/${var.cluster_name}/${var.service_name}"
  scalable_dimension = "ecs:service:DesiredCount"
  min_capacity       = 2
  max_capacity       = 10
}

resource "aws_appautoscaling_policy" "cpu" {
  name               = "shorty-cpu-60"
  policy_type        = "TargetTrackingScaling"
  service_namespace  = aws_appautoscaling_target.shorty.service_namespace
  resource_id        = aws_appautoscaling_target.shorty.resource_id
  scalable_dimension = aws_appautoscaling_target.shorty.scalable_dimension

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "ECSServiceAverageCPUUtilization"
    }
    target_value       = 60
    scale_out_cooldown = 60
    scale_in_cooldown  = 300
  }
}

resource "aws_appautoscaling_policy" "memory" {
  name               = "shorty-memory-75"
  policy_type        = "TargetTrackingScaling"
  service_namespace  = aws_appautoscaling_target.shorty.service_namespace
  resource_id        = aws_appautoscaling_target.shorty.resource_id
  scalable_dimension = aws_appautoscaling_target.shorty.scalable_dimension

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "ECSServiceAverageMemoryUtilization"
    }
    target_value       = 75
    scale_out_cooldown = 60
    scale_in_cooldown  = 300
  }
}

resource "aws_appautoscaling_policy" "requests" {
  name               = "shorty-requests-1000"
  policy_type        = "TargetTrackingScaling"
  service_namespace  = aws_appautoscaling_target.shorty.service_namespace
  resource_id        = aws_appautoscaling_target.shorty.resource_id
  scalable_dimension = aws_appautoscaling_target.shorty.scalable_dimension

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "ALBRequestCountPerTarget"
      # app/<lb-name>/<id>/targetgroup/<tg-name>/<id>
      resource_label = "${data.aws_lb.main.arn_suffix}/${data.aws_lb_target_group.shorty.arn_suffix}"
    }
    target_value       = 1000 # requests per task per minute
    scale_out_cooldown = 60
    scale_in_cooldown  = 300
  }
}

# Task role permission for task scale-in protection (set from inside the task).
data "aws_iam_policy_document" "task_protection" {
  statement {
    actions   = ["ecs:UpdateTaskProtection", "ecs:GetTaskProtection"]
    resources = ["arn:aws:ecs:ap-south-1:111122223333:task/${var.cluster_name}/*"]
  }
}

output "task_protection_policy" {
  value = data.aws_iam_policy_document.task_protection.json
}
