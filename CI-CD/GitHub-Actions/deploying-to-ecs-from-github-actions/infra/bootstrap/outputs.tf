output "ecr_repository_url" {
  value = aws_ecr_repository.shorty.repository_url
}

output "image_role_arn" {
  description = "Put this in the AWS_IMAGE_ROLE_ARN repository variable"
  value       = aws_iam_role.image.arn
}

output "tf_plan_role_arn" {
  value = aws_iam_role.tf_plan.arn
}

output "tf_apply_role_arn" {
  value = aws_iam_role.tf_apply.arn
}

output "deploy_role_arn" {
  value = aws_iam_role.deploy.arn
}
