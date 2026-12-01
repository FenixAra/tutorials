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

variable "alert_email" {
  type    = string
  default = "alerts@example.com"
}

# The log group the ECS task writes to with the awslogs driver.
resource "aws_cloudwatch_log_group" "shorty" {
  name              = "/ecs/shorty"
  retention_in_days = 30
}

# Turns every JSON request log line with status >= 500 into a count.
resource "aws_cloudwatch_log_metric_filter" "http_5xx" {
  name           = "shorty-5xx"
  log_group_name = aws_cloudwatch_log_group.shorty.name
  pattern        = "{ ($.msg = \"request\") && ($.status >= 500) }"

  metric_transformation {
    namespace     = "Shorty"
    name          = "Http5xx"
    value         = "1"
    default_value = "0"
    unit          = "Count"
  }
}

resource "aws_sns_topic" "alerts" {
  name = "shorty-alerts"
}

# AWS emails a confirmation link; nothing is sent until someone clicks it.
resource "aws_sns_topic_subscription" "email" {
  topic_arn = aws_sns_topic.alerts.arn
  protocol  = "email"
  endpoint  = var.alert_email
}

resource "aws_cloudwatch_metric_alarm" "http_5xx" {
  alarm_name        = "shorty-5xx"
  alarm_description = "shorty returned 5 or more 5xx responses a minute in 3 of the last 5 minutes"

  namespace   = "Shorty"
  metric_name = "Http5xx"
  statistic   = "Sum"
  period      = 60

  comparison_operator = "GreaterThanOrEqualToThreshold"
  threshold           = 5
  evaluation_periods  = 5
  datapoints_to_alarm = 3
  treat_missing_data  = "notBreaching"

  alarm_actions = [aws_sns_topic.alerts.arn]
  ok_actions    = [aws_sns_topic.alerts.arn]
}

# Alarm on the error log level too, using a second filter.
resource "aws_cloudwatch_log_metric_filter" "errors" {
  name           = "shorty-error-logs"
  log_group_name = aws_cloudwatch_log_group.shorty.name
  pattern        = "{ $.level = \"ERROR\" }"

  metric_transformation {
    namespace     = "Shorty"
    name          = "ErrorLogs"
    value         = "1"
    default_value = "0"
  }
}

output "alerts_topic_arn" {
  value = aws_sns_topic.alerts.arn
}
