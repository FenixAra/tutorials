output "ecr_repository_url" {
  value = aws_ecr_repository.shorty.repository_url
}

output "image_role_arn" {
  description = "Put this in the AWS_IMAGE_ROLE_ARN repository variable"
  value       = aws_iam_role.image.arn
}
