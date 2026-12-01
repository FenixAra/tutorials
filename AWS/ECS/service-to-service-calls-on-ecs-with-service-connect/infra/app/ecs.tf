data "aws_ecr_repository" "shorty" {
  name = "shorty"
}

resource "aws_ecs_cluster" "main" {
  name = "shorty"

  # Services in this cluster join this namespace unless they say otherwise.
  service_connect_defaults {
    namespace = aws_service_discovery_http_namespace.shorty.arn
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
  # +256 CPU for the Service Connect proxy. 512 CPU needs at least 1 GB on Fargate.
  cpu                = 512
  memory             = 1024
  execution_role_arn = aws_iam_role.execution.arn
  task_role_arn      = aws_iam_role.task.arn

  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = "ARM64"
  }

  container_definitions = jsonencode([
    {
      name      = "shorty"
      image     = "${data.aws_ecr_repository.shorty.repository_url}:${var.image_tag}"
      essential = true

      # The name is what Service Connect refers to; appProtocol "http" turns on
      # request counts, status codes and latency metrics.
      portMappings = [{ name = "http", containerPort = 8080, protocol = "tcp", appProtocol = "http" }]

      environment = [
        { name = "PORT", value = "8080" },
        { name = "BASE_URL", value = "https://${var.domain_name}" },
        { name = "LOG_LEVEL", value = "info" },
        # "redis" resolves through the Service Connect proxy in this task.
        { name = "REDIS_URL", value = "redis://redis:6379/0" },
        { name = "SHUTDOWN_TIMEOUT", value = "20s" },
      ]
      secrets = [
        { name = "DATABASE_URL", valueFrom = local.database_url_arn },
      ]

      user                   = "65532"
      readonlyRootFilesystem = true
      linuxParameters = {
        capabilities = { drop = ["ALL"] }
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

  service_connect_configuration {
    enabled   = true
    namespace = aws_service_discovery_http_namespace.shorty.arn

    # Other services in the namespace can call http://shorty:8080
    service {
      port_name      = "http"
      discovery_name = "shorty"
      client_alias {
        port     = 8080
        dns_name = "shorty"
      }
    }

    log_configuration {
      log_driver = "awslogs"
      options = {
        awslogs-group         = aws_cloudwatch_log_group.shorty.name
        awslogs-region        = var.region
        awslogs-stream-prefix = "sc-proxy"
      }
    }
  }

  # Terraform creates the service; the deploy workflow moves it to new task
  # definition revisions after that. Without this, every plan would try to
  # roll the service back to the revision Terraform knows about.
  lifecycle {
    ignore_changes = [task_definition]
  }

  # Start the server side first, so shorty's tasks can resolve "redis".
  depends_on = [aws_lb_listener.https, aws_ecs_service.redis]
}
