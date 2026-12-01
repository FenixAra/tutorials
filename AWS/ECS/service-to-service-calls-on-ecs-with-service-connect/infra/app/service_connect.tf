# Service Connect: one namespace, Redis as a second ECS service, shorty
# talking to it as redis:6379.

resource "aws_service_discovery_http_namespace" "shorty" {
  name        = "shorty"
  description = "Service Connect namespace for shorty and its helpers"
}

# Tasks in the namespace talk to each other's proxies on the container port.
resource "aws_vpc_security_group_ingress_rule" "tasks_http_from_tasks" {
  security_group_id            = aws_security_group.tasks.id
  referenced_security_group_id = aws_security_group.tasks.id
  ip_protocol                  = "tcp"
  from_port                    = 8080
  to_port                      = 8080
}

resource "aws_security_group" "redis" {
  name        = "shorty-redis"
  description = "redis: 6379 from shorty tasks only"
  vpc_id      = aws_vpc.main.id
}

resource "aws_vpc_security_group_ingress_rule" "redis_from_tasks" {
  security_group_id            = aws_security_group.redis.id
  referenced_security_group_id = aws_security_group.tasks.id
  ip_protocol                  = "tcp"
  from_port                    = 6379
  to_port                      = 6379
}

resource "aws_vpc_security_group_egress_rule" "redis_all" {
  security_group_id = aws_security_group.redis.id
  cidr_ipv4         = "0.0.0.0/0"
  ip_protocol       = "-1"
}

resource "aws_ecs_task_definition" "redis" {
  family                   = "shorty-redis"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = 512
  memory                   = 1024
  execution_role_arn       = aws_iam_role.execution.arn

  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = "ARM64"
  }

  container_definitions = jsonencode([
    {
      name = "redis"
      # Docker Hub's official image, through the ECR Public mirror.
      image     = "public.ecr.aws/docker/library/redis:8-alpine"
      essential = true
      # A cache only, same flags as the compose file.
      command = ["redis-server", "--save", "", "--appendonly", "no", "--maxmemory", "256mb", "--maxmemory-policy", "allkeys-lru"]

      # No appProtocol: Redis is plain TCP, so we get connection and byte
      # metrics, but no request counts.
      portMappings = [{ name = "redis", containerPort = 6379, protocol = "tcp" }]

      logConfiguration = {
        logDriver = "awslogs"
        options = {
          awslogs-group         = aws_cloudwatch_log_group.shorty.name
          awslogs-region        = var.region
          awslogs-stream-prefix = "redis"
        }
      }
    }
  ])
}

resource "aws_ecs_service" "redis" {
  name            = "redis"
  cluster         = aws_ecs_cluster.main.id
  task_definition = aws_ecs_task_definition.redis.arn
  desired_count   = 1
  launch_type     = "FARGATE"

  network_configuration {
    subnets          = aws_subnet.public[*].id
    security_groups  = [aws_security_group.redis.id]
    assign_public_ip = true # to pull the image; nothing can connect in from outside
  }

  service_connect_configuration {
    enabled   = true
    namespace = aws_service_discovery_http_namespace.shorty.arn

    service {
      port_name      = "redis"
      discovery_name = "redis"
      client_alias {
        port     = 6379
        dns_name = "redis"
      }
    }
  }
}
