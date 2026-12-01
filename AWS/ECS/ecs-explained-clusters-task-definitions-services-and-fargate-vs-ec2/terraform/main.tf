terraform {
  required_version = ">= 1.11"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }
}

provider "aws" {
  region = "ap-south-1"
}

variable "image" {
  type    = string
  default = "111122223333.dkr.ecr.ap-south-1.amazonaws.com/shorty:1.0.0"
}

variable "subnet_ids" {
  type = list(string)
}

variable "security_group_ids" {
  type = list(string)
}

# ---------- cluster: just a name and some settings ----------

resource "aws_ecs_cluster" "main" {
  name = "shorty"

  setting {
    name  = "containerInsights"
    value = "enabled"
  }
}

resource "aws_cloudwatch_log_group" "shorty" {
  name              = "/ecs/shorty"
  retention_in_days = 14
}

# ---------- execution role: used by ECS to START the task ----------

data "aws_iam_policy_document" "ecs_tasks_trust" {
  statement {
    actions = ["sts:AssumeRole"]
    principals {
      type        = "Service"
      identifiers = ["ecs-tasks.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "execution" {
  name               = "shorty-execution"
  assume_role_policy = data.aws_iam_policy_document.ecs_tasks_trust.json
}

# pull from ECR + write to CloudWatch Logs
resource "aws_iam_role_policy_attachment" "execution" {
  role       = aws_iam_role.execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy"
}

# ---------- task role: used by YOUR CODE while it runs ----------

resource "aws_iam_role" "task" {
  name               = "shorty-task"
  assume_role_policy = data.aws_iam_policy_document.ecs_tasks_trust.json
}

# Example: the app writes exports to one S3 prefix. Nothing else.
resource "aws_iam_role_policy" "task" {
  name = "shorty-app"
  role = aws_iam_role.task.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect   = "Allow"
      Action   = ["s3:PutObject"]
      Resource = "arn:aws:s3:::shorty-exports-111122223333/exports/*"
    }]
  })
}

# ---------- task definition: the recipe ----------

resource "aws_ecs_task_definition" "shorty" {
  family                   = "shorty"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = "256"
  memory                   = "512"
  execution_role_arn       = aws_iam_role.execution.arn
  task_role_arn            = aws_iam_role.task.arn

  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = "ARM64"
  }

  container_definitions = jsonencode([{
    name         = "shorty"
    image        = var.image
    essential    = true
    portMappings = [{ containerPort = 8080, protocol = "tcp" }]
    environment = [
      { name = "PORT", value = "8080" },
      { name = "LOG_LEVEL", value = "info" }
    ]
    healthCheck = {
      command     = ["CMD", "/shorty", "healthcheck"]
      interval    = 15
      timeout     = 3
      retries     = 3
      startPeriod = 10
    }
    logConfiguration = {
      logDriver = "awslogs"
      options = {
        awslogs-group         = aws_cloudwatch_log_group.shorty.name
        awslogs-region        = "ap-south-1"
        awslogs-stream-prefix = "shorty"
      }
    }
  }])
}

# ---------- service: keep N copies running, replace them on deploy ----------

resource "aws_ecs_service" "shorty" {
  name            = "shorty"
  cluster         = aws_ecs_cluster.main.id
  task_definition = aws_ecs_task_definition.shorty.arn
  desired_count   = 2
  launch_type     = "FARGATE"

  deployment_minimum_healthy_percent = 100
  deployment_maximum_percent         = 200

  deployment_circuit_breaker {
    enable   = true
    rollback = true
  }

  network_configuration {
    subnets          = var.subnet_ids
    security_groups  = var.security_group_ids
    assign_public_ip = false
  }
}
