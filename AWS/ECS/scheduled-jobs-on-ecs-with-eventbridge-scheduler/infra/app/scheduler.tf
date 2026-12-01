# A nightly "shorty prune" run on Fargate, started by EventBridge Scheduler.
# Same task definition as the service, different command.

locals {
  task_family_arn = "arn:aws:ecs:${var.region}:${data.aws_caller_identity.current.account_id}:task-definition/${aws_ecs_task_definition.shorty.family}"
}

resource "aws_scheduler_schedule_group" "shorty" {
  name = "shorty"
}

# --- the role EventBridge Scheduler assumes to call ecs:RunTask ---

data "aws_iam_policy_document" "scheduler_trust" {
  statement {
    actions = ["sts:AssumeRole"]
    principals {
      type        = "Service"
      identifiers = ["scheduler.amazonaws.com"]
    }
    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.current.account_id]
    }
  }
}

resource "aws_iam_role" "scheduler" {
  name               = "shorty-scheduler"
  assume_role_policy = data.aws_iam_policy_document.scheduler_trust.json
}

data "aws_iam_policy_document" "scheduler" {
  statement {
    sid       = "RunShortyTasks"
    actions   = ["ecs:RunTask"]
    resources = [local.task_family_arn, "${local.task_family_arn}:*"]
    condition {
      test     = "ArnEquals"
      variable = "ecs:cluster"
      values   = [aws_ecs_cluster.main.arn]
    }
  }

  # RunTask with managed tags needs this on the new task.
  statement {
    sid       = "TagNewTasks"
    actions   = ["ecs:TagResource"]
    resources = ["arn:aws:ecs:${var.region}:${data.aws_caller_identity.current.account_id}:task/${aws_ecs_cluster.main.name}/*"]
  }

  # ECS hands these two roles to the task, so whoever calls RunTask must be
  # allowed to pass them.
  statement {
    sid       = "PassTaskRoles"
    actions   = ["iam:PassRole"]
    resources = [aws_iam_role.execution.arn, aws_iam_role.task.arn]
  }

  statement {
    sid       = "DeadLetters"
    actions   = ["sqs:SendMessage"]
    resources = [aws_sqs_queue.scheduler_dlq.arn]
  }
}

resource "aws_iam_role_policy" "scheduler" {
  name   = "run-shorty-tasks"
  role   = aws_iam_role.scheduler.id
  policy = data.aws_iam_policy_document.scheduler.json
}

# Runs that Scheduler could not start (after retries) land here.
resource "aws_sqs_queue" "scheduler_dlq" {
  name                      = "shorty-scheduler-dlq"
  message_retention_seconds = 1209600 # 14 days, the maximum
}

# --- the schedule ---

resource "aws_scheduler_schedule" "prune" {
  name       = "shorty-prune"
  group_name = aws_scheduler_schedule_group.shorty.name

  # 02:30 every night, India time. Scheduler handles the time zone.
  schedule_expression          = "cron(30 2 * * ? *)"
  schedule_expression_timezone = "Asia/Kolkata"

  flexible_time_window {
    mode                      = "FLEXIBLE"
    maximum_window_in_minutes = 15
  }

  target {
    arn      = aws_ecs_cluster.main.arn
    role_arn = aws_iam_role.scheduler.arn

    ecs_parameters {
      # Family without a revision: RunTask takes the latest ACTIVE revision,
      # so the job runs whatever the deploy pipeline registered last.
      task_definition_arn = local.task_family_arn
      launch_type         = "FARGATE"
      task_count          = 1
      group               = "prune"

      enable_ecs_managed_tags = true
      propagate_tags          = "TASK_DEFINITION"

      network_configuration {
        subnets          = aws_subnet.public[*].id
        security_groups  = [aws_security_group.tasks.id]
        assign_public_ip = true
      }
    }

    # Becomes the RunTask "overrides": same image, different command.
    input = jsonencode({
      containerOverrides = [{
        name    = "shorty"
        command = ["/shorty", "prune", "--older-than", "2160h"]
      }]
    })

    retry_policy {
      maximum_event_age_in_seconds = 3600
      maximum_retry_attempts       = 3
    }

    dead_letter_config {
      arn = aws_sqs_queue.scheduler_dlq.arn
    }
  }
}
