variable "region" {
  type    = string
  default = "ap-south-1"
}

variable "project" {
  type    = string
  default = "shorty"
}

variable "environment" {
  type        = string
  description = "Which environment this is: dev, staging or prod."

  validation {
    condition     = contains(["dev", "staging", "prod"], var.environment)
    error_message = "environment must be one of dev, staging or prod."
  }
}

variable "buckets" {
  description = "Buckets to create, keyed by a short name."
  type = map(object({
    versioning  = optional(bool, false)
    expire_days = optional(number)
  }))

  validation {
    condition     = alltrue([for k in keys(var.buckets) : can(regex("^[a-z0-9-]+$", k))])
    error_message = "Bucket keys may only use lowercase letters, digits and hyphens."
  }
}
