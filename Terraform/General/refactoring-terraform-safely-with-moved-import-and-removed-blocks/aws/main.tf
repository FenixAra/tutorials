# The code after the refactor. refactor.tf holds the moved, removed and import blocks.

resource "aws_s3_bucket" "backups" {
  bucket = "example-com-backups"
}

module "web_sg" {
  source = "./modules/web_sg"
  vpc_id = var.vpc_id
}

resource "aws_cloudwatch_log_group" "app" {
  for_each          = toset(["shorty", "worker"])
  name              = "/app/${each.key}"
  retention_in_days = 30
}

variable "vpc_id" {
  type    = string
  default = "vpc-0123456789abcdef0"
}
