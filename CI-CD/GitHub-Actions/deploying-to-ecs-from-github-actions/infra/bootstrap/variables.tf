variable "region" {
  type    = string
  default = "ap-south-1"
}

variable "github_repo" {
  description = "owner/name of the GitHub repository that may assume the CI roles"
  type        = string
  default     = "fenixara/shorty"
}

variable "state_bucket" {
  description = "S3 bucket that holds Terraform state (see the TF-2 post)"
  type        = string
  default     = "shorty-tfstate-111122223333"
}
