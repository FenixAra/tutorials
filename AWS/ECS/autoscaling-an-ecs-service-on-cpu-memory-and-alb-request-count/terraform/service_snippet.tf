# The service from ECS-2 needs one change once autoscaling owns desired_count:
# without ignore_changes, every terraform apply resets it to 2.
resource "aws_ecs_service" "shorty_example" {
  name            = "shorty-example"
  cluster         = "shorty"
  task_definition = "shorty:7"
  desired_count   = 2
  launch_type     = "FARGATE"

  network_configuration {
    subnets = ["subnet-0123456789abcdef0"]
  }

  lifecycle {
    ignore_changes = [desired_count]
  }
}
