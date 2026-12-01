output "instance_id" {
  value = aws_instance.web.id
}

output "ami_id" {
  value = data.aws_ami.ubuntu.id
}

output "url" {
  value = "http://${aws_instance.web.public_dns}"
}
