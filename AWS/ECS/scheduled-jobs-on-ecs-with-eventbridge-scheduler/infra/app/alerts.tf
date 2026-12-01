# Scheduler only knows whether RunTask was accepted. Whether prune actually
# worked is in the ECS "Task State Change" event when the task stops.

resource "aws_sns_topic" "jobs" {
  name = "shorty-jobs"
}

resource "aws_sns_topic_subscription" "jobs_email" {
  topic_arn = aws_sns_topic.jobs.arn
  protocol  = "email"
  endpoint  = var.alert_email
}

data "aws_iam_policy_document" "jobs_topic" {
  statement {
    actions   = ["sns:Publish"]
    resources = [aws_sns_topic.jobs.arn]
    principals {
      type        = "Service"
      identifiers = ["events.amazonaws.com"]
    }
    condition {
      test     = "ArnEquals"
      variable = "aws:SourceArn"
      values   = [aws_cloudwatch_event_rule.prune_failed.arn]
    }
  }

  statement {
    actions   = ["sns:Publish"]
    resources = [aws_sns_topic.jobs.arn]
    principals {
      type        = "Service"
      identifiers = ["cloudwatch.amazonaws.com"]
    }
    condition {
      test     = "ArnEquals"
      variable = "aws:SourceArn"
      values   = [aws_cloudwatch_metric_alarm.scheduler_dlq.arn]
    }
  }
}

resource "aws_sns_topic_policy" "jobs" {
  arn    = aws_sns_topic.jobs.arn
  policy = data.aws_iam_policy_document.jobs_topic.json
}

# A prune task stopped with a non-zero exit code, or never started at all.
resource "aws_cloudwatch_event_rule" "prune_failed" {
  name = "shorty-prune-failed"
  event_pattern = jsonencode({
    source      = ["aws.ecs"]
    detail-type = ["ECS Task State Change"]
    detail = {
      clusterArn = [aws_ecs_cluster.main.arn]
      group      = ["prune"]
      lastStatus = ["STOPPED"]
      "$or" = [
        { containers = { exitCode = [{ "anything-but" = 0 }] } },
        { stopCode = ["TaskFailedToStart"] },
      ]
    }
  })
}

resource "aws_cloudwatch_event_target" "prune_failed" {
  rule = aws_cloudwatch_event_rule.prune_failed.name
  arn  = aws_sns_topic.jobs.arn

  input_transformer {
    input_paths = {
      task   = "$.detail.taskArn"
      reason = "$.detail.stoppedReason"
      code   = "$.detail.containers[0].exitCode"
    }
    input_template = "\"shorty prune failed: exit <code>, <reason>, task <task>\""
  }
}

# Scheduler gave up starting the task: something is in the DLQ.
resource "aws_cloudwatch_metric_alarm" "scheduler_dlq" {
  alarm_name          = "shorty-scheduler-dlq-not-empty"
  namespace           = "AWS/SQS"
  metric_name         = "ApproximateNumberOfMessagesVisible"
  dimensions          = { QueueName = aws_sqs_queue.scheduler_dlq.name }
  statistic           = "Maximum"
  period              = 300
  evaluation_periods  = 1
  threshold           = 0
  comparison_operator = "GreaterThanThreshold"
  treat_missing_data  = "notBreaching"
  alarm_actions       = [aws_sns_topic.jobs.arn]
}
