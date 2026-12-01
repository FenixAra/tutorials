variable "vpc_id" {
  type    = string
  default = "vpc-0123456789abcdef0"
}

variable "admin_cidr" {
  description = "Who may SSH in. Set this to your office or VPN range."
  type        = string
  default     = "10.0.0.0/8"
}

resource "aws_security_group" "app" {
  #checkov:skip=CKV2_AWS_5:attached to the instance in another stack
  name        = "app"
  description = "shorty app server"
  vpc_id      = var.vpc_id
}

resource "aws_vpc_security_group_ingress_rule" "https" {
  security_group_id = aws_security_group.app.id
  description       = "HTTPS from anywhere"
  cidr_ipv4         = "0.0.0.0/0"
  ip_protocol       = "tcp"
  from_port         = 443
  to_port           = 443
}

resource "aws_vpc_security_group_ingress_rule" "ssh" {
  security_group_id = aws_security_group.app.id
  description       = "SSH for admins"
  cidr_ipv4         = var.admin_cidr
  ip_protocol       = "tcp"
  from_port         = 22
  to_port           = 22
}

resource "aws_security_group" "legacy" {
  name        = "legacy"
  description = "old style inline rules"
  vpc_id      = var.vpc_id

  ingress {
    description = "everything for admins"
    from_port   = 0
    to_port     = 65535
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
