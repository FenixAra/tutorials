variable "region" {
  type    = string
  default = "ap-south-1"
}

variable "gitlab_project_path" {
  description = "group/project on gitlab.com, used in the sub claim"
  type        = string
  default     = "fenixara/shorty"
}

variable "gitlab_project_id" {
  description = "numeric project ID (Settings > General). Survives renames and transfers."
  type        = string
}

variable "deploy_branch" {
  type    = string
  default = "main"
}

variable "ecr_repository" {
  type    = string
  default = "shorty"
}

variable "ecs_cluster" {
  type    = string
  default = "shorty"
}

variable "ecs_service" {
  type    = string
  default = "shorty-api"
}
