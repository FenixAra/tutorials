variable "region" {
  type    = string
  default = "ap-south-1"
}

variable "domain_name" {
  description = "Public name for shorty, e.g. s.example.com"
  type        = string
  default     = "s.example.com"
}

variable "zone_name" {
  description = "Route 53 public hosted zone that domain_name lives in"
  type        = string
  default     = "example.com"
}

variable "image_tag" {
  description = "Tag in the shorty ECR repo for the FIRST deploy. CI deploys after that."
  type        = string
  default     = "main"
}

variable "desired_count" {
  type    = number
  default = 2
}

variable "database_url_parameter" {
  description = "SSM SecureString parameter that holds DATABASE_URL"
  type        = string
  default     = "/shorty/prod/database_url"
}

variable "vpc_cidr" {
  type    = string
  default = "10.20.0.0/16"
}

variable "enable_exec" {
  description = "Turn on ECS Exec for the shorty service (uses the -debug image)"
  type        = bool
  default     = false
}
