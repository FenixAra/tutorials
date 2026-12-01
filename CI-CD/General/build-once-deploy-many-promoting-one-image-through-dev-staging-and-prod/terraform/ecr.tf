terraform {
  required_version = ">= 1.10"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }
}

resource "aws_ecr_repository" "shorty" {
  name                 = "shorty"
  image_tag_mutability = "IMMUTABLE" # pushing an existing tag again fails

  image_scanning_configuration {
    scan_on_push = true
  }
}
