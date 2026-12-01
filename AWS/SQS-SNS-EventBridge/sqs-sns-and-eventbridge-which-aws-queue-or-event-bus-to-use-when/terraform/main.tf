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

locals {
  name = "shorty"
}

# ---------------------------------------------------------------- SQS
# One work queue with a dead-letter queue. The worker gets 60 seconds per
# message and extends that while it is still busy.

resource "aws_sqs_queue" "clicks_dlq" {
  name                      = "${local.name}-clicks-dlq"
  message_retention_seconds = 1209600 # 14 days, the maximum
}

resource "aws_sqs_queue" "clicks" {
  name                       = "${local.name}-clicks"
  visibility_timeout_seconds = 60
  receive_wait_time_seconds  = 20 # long polling
  message_retention_seconds  = 345600

  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.clicks_dlq.arn
    maxReceiveCount     = 5
  })
}

resource "aws_sqs_queue_redrive_allow_policy" "clicks_dlq" {
  queue_url = aws_sqs_queue.clicks_dlq.id

  redrive_allow_policy = jsonencode({
    redrivePermission = "byQueue"
    sourceQueueArns   = [aws_sqs_queue.clicks.arn]
  })
}

# ---------------------------------------------------------------- SNS fan-out
# link.created goes to a topic; two queues subscribe to it.

resource "aws_sns_topic" "links" {
  name = "${local.name}-links"
}

resource "aws_sqs_queue" "subscriber_dlq" {
  for_each = toset(["preview", "audit"])

  name                      = "${local.name}-${each.key}-dlq"
  message_retention_seconds = 1209600
}

resource "aws_sqs_queue" "subscriber" {
  for_each = toset(["preview", "audit"])

  name                       = "${local.name}-${each.key}"
  visibility_timeout_seconds = 30
  receive_wait_time_seconds  = 20

  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.subscriber_dlq[each.key].arn
    maxReceiveCount     = 5
  })
}

data "aws_iam_policy_document" "from_sns" {
  for_each = aws_sqs_queue.subscriber

  statement {
    actions   = ["sqs:SendMessage"]
    resources = [each.value.arn]

    principals {
      type        = "Service"
      identifiers = ["sns.amazonaws.com"]
    }

    condition {
      test     = "ArnEquals"
      variable = "aws:SourceArn"
      values   = [aws_sns_topic.links.arn]
    }
  }
}

resource "aws_sqs_queue_policy" "from_sns" {
  for_each = aws_sqs_queue.subscriber

  queue_url = each.value.id
  policy    = data.aws_iam_policy_document.from_sns[each.key].json
}

resource "aws_sns_topic_subscription" "subscriber" {
  for_each = aws_sqs_queue.subscriber

  topic_arn            = aws_sns_topic.links.arn
  protocol             = "sqs"
  endpoint             = each.value.arn
  raw_message_delivery = true

  # The audit queue only wants links created through the admin API.
  filter_policy = each.key == "audit" ? jsonencode({ origin = ["admin"] }) : null
}

# ---------------------------------------------------------------- EventBridge
# A custom bus. A rule sends link.deleted events from shorty to a queue.

resource "aws_cloudwatch_event_bus" "shorty" {
  name = local.name
}

resource "aws_cloudwatch_event_rule" "link_deleted" {
  name           = "${local.name}-link-deleted"
  event_bus_name = aws_cloudwatch_event_bus.shorty.name

  event_pattern = jsonencode({
    source        = ["shorty.links"]
    "detail-type" = ["link.deleted"]
  })
}

resource "aws_sqs_queue" "cleanup_dlq" {
  name                      = "${local.name}-cleanup-dlq"
  message_retention_seconds = 1209600
}

resource "aws_sqs_queue" "cleanup" {
  name                       = "${local.name}-cleanup"
  visibility_timeout_seconds = 30
  receive_wait_time_seconds  = 20
}

resource "aws_cloudwatch_event_target" "cleanup" {
  rule           = aws_cloudwatch_event_rule.link_deleted.name
  event_bus_name = aws_cloudwatch_event_bus.shorty.name
  arn            = aws_sqs_queue.cleanup.arn

  retry_policy {
    maximum_event_age_in_seconds = 3600
    maximum_retry_attempts       = 10
  }

  # Events EventBridge could not deliver end up here.
  dead_letter_config {
    arn = aws_sqs_queue.cleanup_dlq.arn
  }
}

data "aws_iam_policy_document" "from_events" {
  for_each = {
    cleanup     = aws_sqs_queue.cleanup.arn
    cleanup_dlq = aws_sqs_queue.cleanup_dlq.arn
  }

  statement {
    actions   = ["sqs:SendMessage"]
    resources = [each.value]

    principals {
      type        = "Service"
      identifiers = ["events.amazonaws.com"]
    }

    condition {
      test     = "ArnEquals"
      variable = "aws:SourceArn"
      values   = [aws_cloudwatch_event_rule.link_deleted.arn]
    }
  }
}

resource "aws_sqs_queue_policy" "from_events" {
  for_each = {
    cleanup     = aws_sqs_queue.cleanup.id
    cleanup_dlq = aws_sqs_queue.cleanup_dlq.id
  }

  queue_url = each.value
  policy    = data.aws_iam_policy_document.from_events[each.key].json
}

output "clicks_queue_url" {
  value = aws_sqs_queue.clicks.id
}

output "links_topic_arn" {
  value = aws_sns_topic.links.arn
}

output "event_bus_name" {
  value = aws_cloudwatch_event_bus.shorty.name
}
