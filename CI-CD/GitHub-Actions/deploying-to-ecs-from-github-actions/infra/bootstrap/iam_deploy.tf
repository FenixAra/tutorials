# Role for the deploy workflow. Same trust as terraform apply: only jobs in
# the "production" environment. It can register task definitions, run the
# migration task and update the one service, nothing else.

data "aws_caller_identity" "current" {}

locals {
  ecs_prefix = "arn:aws:ecs:${var.region}:${data.aws_caller_identity.current.account_id}"
  iam_prefix = "arn:aws:iam::${data.aws_caller_identity.current.account_id}"
}

resource "aws_iam_role" "deploy" {
  name               = "shorty-gha-deploy"
  assume_role_policy = data.aws_iam_policy_document.tf_apply_trust.json
}

data "aws_iam_policy_document" "deploy" {
  statement {
    sid = "TaskDefinitions"
    actions = [
      "ecs:DescribeTaskDefinition",
      "ecs:RegisterTaskDefinition",
    ]
    resources = ["*"] # these two don't support resource-level permissions
  }

  # The render action copies the old revision's tags (app, managed_by) into the
  # new one, and tagging on create needs its own permission.
  statement {
    sid       = "TagOnRegister"
    actions   = ["ecs:TagResource"]
    resources = ["*"]
    condition {
      test     = "StringEquals"
      variable = "ecs:CreateAction"
      values   = ["RegisterTaskDefinition"]
    }
  }

  statement {
    sid       = "RunMigration"
    actions   = ["ecs:RunTask"]
    resources = ["${local.ecs_prefix}:task-definition/shorty:*"]
  }

  statement {
    sid       = "WatchTasks"
    actions   = ["ecs:DescribeTasks"]
    resources = ["${local.ecs_prefix}:task/shorty/*"]
  }

  statement {
    sid       = "UpdateService"
    actions   = ["ecs:DescribeServices", "ecs:UpdateService"]
    resources = ["${local.ecs_prefix}:service/shorty/shorty"]
  }

  statement {
    sid       = "CheckImageExists"
    actions   = ["ecr:DescribeImages"]
    resources = [aws_ecr_repository.shorty.arn]
  }

  statement {
    sid     = "PassTaskRoles"
    actions = ["iam:PassRole"]
    resources = [
      "${local.iam_prefix}:role/shorty-execution",
      "${local.iam_prefix}:role/shorty-task",
    ]
    condition {
      test     = "StringEquals"
      variable = "iam:PassedToService"
      values   = ["ecs-tasks.amazonaws.com"]
    }
  }
}

resource "aws_iam_role_policy" "deploy" {
  name   = "deploy-shorty"
  role   = aws_iam_role.deploy.id
  policy = data.aws_iam_policy_document.deploy.json
}
