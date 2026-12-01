variable "vpc_id" {
  type = string
}

resource "aws_security_group" "this" {
  name        = "web"
  description = "HTTPS from anywhere"
  vpc_id      = var.vpc_id
}

resource "aws_vpc_security_group_ingress_rule" "https" {
  security_group_id = aws_security_group.this.id
  cidr_ipv4         = "0.0.0.0/0"
  from_port         = 443
  to_port           = 443
  ip_protocol       = "tcp"
}

output "id" {
  value = aws_security_group.this.id
}
