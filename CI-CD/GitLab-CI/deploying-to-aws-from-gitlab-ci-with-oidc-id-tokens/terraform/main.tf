data "aws_caller_identity" "current" {}

locals {
  account_id = data.aws_caller_identity.current.account_id
  audience   = "sts.amazonaws.com"
}

# One per AWS account. AWS checks gitlab.com's TLS cert against its own trusted CAs,
# so no thumbprint_list is needed.
resource "aws_iam_openid_connect_provider" "gitlab" {
  url            = "https://gitlab.com"
  client_id_list = [local.audience]
}

resource "aws_iam_role" "gitlab_deploy" {
  name                 = "gitlab-shorty-deploy"
  max_session_duration = 3600

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Federated = aws_iam_openid_connect_provider.gitlab.arn }
      Action    = "sts:AssumeRoleWithWebIdentity"
      Condition = {
        StringEquals = {
          "gitlab.com:aud"           = local.audience
          "gitlab.com:sub"           = "project_path:${var.gitlab_project_path}:ref_type:branch:ref:${var.deploy_branch}"
          "gitlab.com:project_id"    = var.gitlab_project_id
          "gitlab.com:ref_protected" = "true"
        }
      }
    }]
  })
}

# What the deploy job may do: push to one ECR repo and roll one ECS service.
resource "aws_iam_role_policy" "deploy" {
  name = "deploy-shorty"
  role = aws_iam_role.gitlab_deploy.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid      = "EcrLogin"
        Effect   = "Allow"
        Action   = "ecr:GetAuthorizationToken"
        Resource = "*"
      },
      {
        Sid    = "EcrPush"
        Effect = "Allow"
        Action = [
          "ecr:BatchCheckLayerAvailability",
          "ecr:BatchGetImage",
          "ecr:CompleteLayerUpload",
          "ecr:GetDownloadUrlForLayer",
          "ecr:InitiateLayerUpload",
          "ecr:PutImage",
          "ecr:UploadLayerPart",
        ]
        Resource = "arn:aws:ecr:${var.region}:${local.account_id}:repository/${var.ecr_repository}"
      },
      {
        Sid      = "EcsRoll"
        Effect   = "Allow"
        Action   = ["ecs:UpdateService", "ecs:DescribeServices"]
        Resource = "arn:aws:ecs:${var.region}:${local.account_id}:service/${var.ecs_cluster}/${var.ecs_service}"
      },
    ]
  })
}

output "role_arn" {
  value = aws_iam_role.gitlab_deploy.arn
}
