resource "aws_ecr_repository" "shorty" {
  name = "shorty"

  # sha-* and version tags can never be overwritten. Only "main" may move.
  image_tag_mutability = "IMMUTABLE_WITH_EXCLUSION"
  image_tag_mutability_exclusion_filter {
    filter      = "main"
    filter_type = "WILDCARD"
  }

  image_scanning_configuration {
    scan_on_push = true
  }
}

resource "aws_ecr_lifecycle_policy" "shorty" {
  repository = aws_ecr_repository.shorty.name

  policy = jsonencode({
    rules = [
      {
        rulePriority = 1
        description  = "keep release images (v1.2.3) forever"
        selection = {
          tagStatus      = "tagged"
          tagPatternList = ["v*"]
          countType      = "imageCountMoreThan"
          countNumber    = 9999
        }
        action = { type = "expire" }
      },
      {
        rulePriority = 2
        description  = "keep the last 50 other images"
        selection = {
          tagStatus   = "any"
          countType   = "imageCountMoreThan"
          countNumber = 50
        }
        action = { type = "expire" }
      },
    ]
  })
}
