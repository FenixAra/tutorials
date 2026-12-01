variable "name" {
  description = "Name used for the VPC and as a prefix for everything in it."
  type        = string
}

variable "cidr_block" {
  description = "CIDR range of the VPC, e.g. 10.20.0.0/16."
  type        = string

  validation {
    condition     = can(cidrhost(var.cidr_block, 0))
    error_message = "cidr_block must be a valid IPv4 CIDR, e.g. 10.20.0.0/16."
  }
}

variable "azs" {
  description = "Availability zones to spread subnets over. One public and one private subnet per zone."
  type        = list(string)

  validation {
    condition     = length(var.azs) >= 1 && length(var.azs) <= 4
    error_message = "Give between 1 and 4 availability zones."
  }
}

variable "subnet_newbits" {
  description = "Bits added to the VPC prefix for each subnet. 8 turns a /16 into /24 subnets."
  type        = number
  default     = 8
}

variable "enable_nat_gateway" {
  description = "Create one NAT gateway so private subnets can reach the internet. Costs money every hour."
  type        = bool
  default     = false
}

variable "tags" {
  description = "Extra tags for every resource."
  type        = map(string)
  default     = {}
}
