# ECS Exec: task role permissions, the session log group and a policy for
# the people who are allowed to open a shell.

resource "aws_cloudwatch_log_group" "exec" {
  name              = "/ecs/shorty-exec"
  retention_in_days = 90
}

# The SSM agent inside the task talks to Session Manager with the TASK role
# (not the execution role), and writes the session log with it too.
data "aws_iam_policy_document" "task_exec" {
  statement {
    sid = "SessionManagerChannels"
    actions = [
      "ssmmessages:CreateControlChannel",
      "ssmmessages:CreateDataChannel",
      "ssmmessages:OpenControlChannel",
      "ssmmessages:OpenDataChannel",
    ]
    resources = ["*"]
  }

  statement {
    sid       = "FindLogGroup"
    actions   = ["logs:DescribeLogGroups"]
    resources = ["*"]
  }

  statement {
    sid = "WriteSessionLog"
    actions = [
      "logs:CreateLogStream",
      "logs:DescribeLogStreams",
      "logs:PutLogEvents",
    ]
    resources = ["${aws_cloudwatch_log_group.exec.arn}:*"]
  }
}

resource "aws_iam_role_policy" "task_exec" {
  count = var.enable_exec ? 1 : 0

  name   = "ecs-exec"
  role   = aws_iam_role.task.id
  policy = data.aws_iam_policy_document.task_exec.json
}

# Attach this to the group or permission set of the people on call.
data "aws_iam_policy_document" "humans_exec" {
  statement {
    sid     = "ExecIntoShortyOnly"
    actions = ["ecs:ExecuteCommand"]
    resources = [
      aws_ecs_cluster.main.arn,
      "arn:aws:ecs:${var.region}:${data.aws_caller_identity.current.account_id}:task/${aws_ecs_cluster.main.name}/*",
    ]
    condition {
      test     = "StringEquals"
      variable = "ecs:container-name"
      values   = ["shorty"]
    }
  }

  statement {
    sid       = "FindTasks"
    actions   = ["ecs:ListTasks", "ecs:DescribeTasks"]
    resources = ["*"]
  }

  # A plain "aws ssm start-session" to the task skips the ECS Exec logging.
  statement {
    sid       = "NoDirectSessions"
    effect    = "Deny"
    actions   = ["ssm:StartSession"]
    resources = ["arn:aws:ecs:${var.region}:${data.aws_caller_identity.current.account_id}:task/${aws_ecs_cluster.main.name}/*"]
  }
}

resource "aws_iam_policy" "humans_exec" {
  name        = "shorty-ecs-exec"
  description = "Open an ECS Exec session into the shorty container"
  policy      = data.aws_iam_policy_document.humans_exec.json
}
