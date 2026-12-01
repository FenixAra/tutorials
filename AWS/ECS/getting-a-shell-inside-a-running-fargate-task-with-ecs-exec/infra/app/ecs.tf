data "aws_ecr_repository" "shorty" {
  name = "shorty"
}

resource "aws_ecs_cluster" "main" {
  name = "shorty"

  # Where ECS Exec writes what people typed and what came back.
  configuration {
    execute_command_configuration {
      logging = "OVERRIDE"

      log_configuration {
        cloud_watch_log_group_name = aws_cloudwatch_log_group.exec.name
      }
    }
  }
}

resource "aws_cloudwatch_log_group" "shorty" {
  name              = "/ecs/shorty"
  retention_in_days = 14
}

resource "aws_security_group" "tasks" {
  name        = "shorty-tasks"
  description = "shorty tasks: 8080 from the ALB only"
  vpc_id      = aws_vpc.main.id
}

resource "aws_vpc_security_group_ingress_rule" "tasks_from_alb" {
  security_group_id            = aws_security_group.tasks.id
  referenced_security_group_id = aws_security_group.alb.id
  ip_protocol                  = "tcp"
  from_port                    = 8080
  to_port                      = 8080
}

# Out to ECR, CloudWatch Logs, SSM and Postgres.
resource "aws_vpc_security_group_egress_rule" "tasks_all" {
  security_group_id = aws_security_group.tasks.id
  cidr_ipv4         = "0.0.0.0/0"
  ip_protocol       = "-1"
}

resource "aws_ecs_task_definition" "shorty" {
  family                   = "shorty"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = 256
  memory                   = 512
  execution_role_arn       = aws_iam_role.execution.arn
  task_role_arn            = aws_iam_role.task.arn

  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = "ARM64"
  }

  container_definitions = jsonencode([
    {
      name = "shorty"
      # The -debug image has a shell, cat and script. ECS Exec needs them.
      image     = "${data.aws_ecr_repository.shorty.repository_url}:${var.image_tag}${var.enable_exec ? "-debug" : ""}"
      essential = true

      portMappings = [{ containerPort = 8080, protocol = "tcp" }]

      environment = [
        { name = "PORT", value = "8080" },
        { name = "BASE_URL", value = "https://${var.domain_name}" },
        { name = "LOG_LEVEL", value = "info" },
        { name = "SHUTDOWN_TIMEOUT", value = "20s" },
      ]
      secrets = [
        { name = "DATABASE_URL", valueFrom = local.database_url_arn },
      ]

      user = "65532"
      # The SSM agent that ECS Exec mounts into the container has to write
      # to the root filesystem, so read-only goes off while exec is on.
      readonlyRootFilesystem = !var.enable_exec
      linuxParameters = {
        capabilities = { drop = ["ALL"] }
        # Reaps the agent's child processes when a session ends.
        initProcessEnabled = true
      }

      healthCheck = {
        command     = ["CMD", "/shorty", "healthcheck"]
        interval    = 10
        timeout     = 3
        retries     = 3
        startPeriod = 10
      }

      # SIGTERM, then SIGKILL after 30s. shorty needs up to 20s to drain.
      stopTimeout = 30

      logConfiguration = {
        logDriver = "awslogs"
        options = {
          awslogs-group         = aws_cloudwatch_log_group.shorty.name
          awslogs-region        = var.region
          awslogs-stream-prefix = "shorty"
        }
      }
    }
  ])
}

resource "aws_ecs_service" "shorty" {
  name            = "shorty"
  cluster         = aws_ecs_cluster.main.id
  task_definition = aws_ecs_task_definition.shorty.arn
  desired_count   = var.desired_count
  launch_type     = "FARGATE"

  # Only new tasks get the agent, so flipping this rolls the service.
  enable_execute_command = var.enable_exec

  network_configuration {
    subnets          = aws_subnet.public[*].id
    security_groups  = [aws_security_group.tasks.id]
    assign_public_ip = true
  }

  load_balancer {
    target_group_arn = aws_lb_target_group.shorty.arn
    container_name   = "shorty"
    container_port   = 8080
  }

  health_check_grace_period_seconds  = 30
  deployment_minimum_healthy_percent = 100
  deployment_maximum_percent         = 200

  deployment_circuit_breaker {
    enable   = true
    rollback = true
  }

  propagate_tags = "SERVICE"

  # Terraform creates the service; the deploy workflow moves it to new task
  # definition revisions after that. Without this, every plan would try to
  # roll the service back to the revision Terraform knows about.
  lifecycle {
    ignore_changes = [task_definition]
  }

  depends_on = [aws_lb_listener.https]
}
