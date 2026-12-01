terraform {
  required_version = ">= 1.17.0"
}

variable "image_tag" {
  type    = string
  default = "dev"
}

output "image_tag" {
  value = var.image_tag
}
