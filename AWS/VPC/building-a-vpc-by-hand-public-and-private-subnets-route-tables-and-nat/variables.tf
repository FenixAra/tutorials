variable "region" {
  type    = string
  default = "ap-south-1"
}

variable "name" {
  type    = string
  default = "shorty"
}

variable "vpc_cidr" {
  type    = string
  default = "10.20.0.0/16"
}

variable "azs" {
  type    = list(string)
  default = ["ap-south-1a", "ap-south-1b"]
}

# "gateway"  - one managed NAT gateway in the first public subnet
# "instance" - one t4g.nano NAT instance in the first public subnet
# "none"     - private subnets get no internet route at all
variable "nat_mode" {
  type    = string
  default = "instance"

  validation {
    condition     = contains(["gateway", "instance", "none"], var.nat_mode)
    error_message = "nat_mode must be gateway, instance or none."
  }
}

# Interface endpoints so SSM works from private subnets without NAT.
variable "ssm_endpoints" {
  type    = bool
  default = false
}
