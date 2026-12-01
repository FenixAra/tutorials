# One per AWS account. GitHub's OIDC issuer; AWS trusts it through its own CA
# list, so no thumbprint is needed any more.
resource "aws_iam_openid_connect_provider" "github" {
  url            = "https://token.actions.githubusercontent.com"
  client_id_list = ["sts.amazonaws.com"]
}
