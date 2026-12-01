output "url" {
  value = "https://${var.domain_name}"
}

output "alb_dns_name" {
  value = aws_lb.shorty.dns_name
}

output "cluster" {
  value = aws_ecs_cluster.main.name
}

output "service" {
  value = aws_ecs_service.shorty.name
}

output "task_family" {
  value = aws_ecs_task_definition.shorty.family
}

output "subnets" {
  value = join(",", aws_subnet.public[*].id)
}

output "task_security_group" {
  value = aws_security_group.tasks.id
}

output "exec_log_group" {
  value = aws_cloudwatch_log_group.exec.name
}
