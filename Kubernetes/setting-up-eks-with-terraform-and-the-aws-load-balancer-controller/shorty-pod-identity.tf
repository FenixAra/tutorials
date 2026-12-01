# shorty reads its config from SSM Parameter Store under /shorty/
data "aws_iam_policy_document" "pod_identity_trust" {
  statement {
    effect  = "Allow"
    actions = ["sts:AssumeRole", "sts:TagSession"]
    principals {
      type        = "Service"
      identifiers = ["pods.eks.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "shorty" {
  name               = "shorty-app"
  assume_role_policy = data.aws_iam_policy_document.pod_identity_trust.json
  tags               = local.tags
}

data "aws_caller_identity" "current" {}

data "aws_iam_policy_document" "shorty" {
  statement {
    actions   = ["ssm:GetParameter", "ssm:GetParametersByPath"]
    resources = ["arn:aws:ssm:${local.region}:${data.aws_caller_identity.current.account_id}:parameter/shorty/*"]
  }
}

resource "aws_iam_role_policy" "shorty" {
  name   = "read-shorty-params"
  role   = aws_iam_role.shorty.id
  policy = data.aws_iam_policy_document.shorty.json
}

resource "aws_eks_pod_identity_association" "shorty" {
  cluster_name    = module.eks.cluster_name
  namespace       = "shorty"
  service_account = "shorty"
  role_arn        = aws_iam_role.shorty.arn
}
