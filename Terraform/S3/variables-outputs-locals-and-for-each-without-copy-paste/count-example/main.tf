provider "aws" {
  region = "ap-south-1"
}

variable "bucket_names" {
  type    = list(string)
  default = ["logs", "uploads", "backups"]
}

resource "aws_s3_bucket" "this" {
  count  = length(var.bucket_names)
  bucket = "shorty-dev-${var.bucket_names[count.index]}-111122223333"
}
