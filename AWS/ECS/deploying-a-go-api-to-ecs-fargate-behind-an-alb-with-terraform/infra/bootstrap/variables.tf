variable "region" {
  type    = string
  default = "ap-south-1"
}

variable "github_repo" {
  description = "owner/name of the GitHub repository that may assume the CI roles"
  type        = string
  default     = "fenixara/shorty"
}
