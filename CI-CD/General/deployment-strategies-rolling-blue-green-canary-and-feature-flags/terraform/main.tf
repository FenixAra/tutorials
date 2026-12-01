terraform {
  required_version = ">= 1.10"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }
}

variable "vpc_id" { type = string }
variable "alb_arn" { type = string }
variable "certificate_arn" { type = string }

variable "canary_percent" {
  description = "Share of requests sent to the canary target group"
  type        = number
  default     = 0
  validation {
    condition     = var.canary_percent >= 0 && var.canary_percent <= 100
    error_message = "canary_percent must be between 0 and 100."
  }
}

locals {
  colors = toset(["stable", "canary"])
}

resource "aws_lb_target_group" "shorty" {
  for_each    = local.colors
  name        = "shorty-${each.key}"
  port        = 8080
  protocol    = "HTTP"
  target_type = "ip"
  vpc_id      = var.vpc_id

  health_check {
    path    = "/readyz"
    matcher = "200"
  }
  deregistration_delay = 30
}

resource "aws_lb_listener" "https" {
  load_balancer_arn = var.alb_arn
  port              = 443
  protocol          = "HTTPS"
  certificate_arn   = var.certificate_arn

  default_action {
    type = "forward"
    forward {
      target_group {
        arn    = aws_lb_target_group.shorty["stable"].arn
        weight = 100 - var.canary_percent
      }
      target_group {
        arn    = aws_lb_target_group.shorty["canary"].arn
        weight = var.canary_percent
      }
      # keep a client on the same side for 10 minutes once it has been picked
      stickiness {
        enabled  = true
        duration = 600
      }
    }
  }
}
