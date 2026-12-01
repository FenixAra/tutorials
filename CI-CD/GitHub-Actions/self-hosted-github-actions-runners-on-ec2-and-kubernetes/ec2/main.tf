terraform {
  required_version = ">= 1.10"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }
}

provider "aws" {
  region = var.region
}

variable "region" {
  type    = string
  default = "ap-south-1"
}

variable "github_repo" {
  description = "owner/name of the repository the runners serve (private repos only)"
  type        = string
  default     = "fenixara/shorty"
}

variable "runner_version" {
  type    = string
  default = "2.338.2"
}

variable "runner_count" {
  description = "How many idle runners to keep waiting for a job"
  type        = number
  default     = 2
}

variable "instance_type" {
  type    = string
  default = "m7i.large"
}

variable "vpc_id" {
  type = string
}

variable "private_subnet_ids" {
  description = "Private subnets with a NAT gateway (runners need outbound HTTPS only)"
  type        = list(string)
}

variable "token_parameter" {
  description = "SSM SecureString holding a fine-grained token with Administration: write on the repo"
  type        = string
  default     = "/github-runner/token"
}

data "aws_caller_identity" "current" {}

data "aws_ssm_parameter" "al2023" {
  name = "/aws/service/ami-amazon-linux-latest/al2023-ami-kernel-default-x86_64"
}

resource "aws_iam_role" "runner" {
  name = "github-runner"
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Service = "ec2.amazonaws.com" }
      Action    = "sts:AssumeRole"
    }]
  })
}

resource "aws_iam_role_policy_attachment" "ssm_core" {
  role       = aws_iam_role.runner.name
  policy_arn = "arn:aws:iam::aws:policy/AmazonSSMManagedInstanceCore"
}

resource "aws_iam_role_policy" "read_token" {
  name = "read-github-token"
  role = aws_iam_role.runner.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect   = "Allow"
      Action   = "ssm:GetParameter"
      Resource = "arn:aws:ssm:${var.region}:${data.aws_caller_identity.current.account_id}:parameter${var.token_parameter}"
    }]
  })
}

resource "aws_iam_instance_profile" "runner" {
  name = "github-runner"
  role = aws_iam_role.runner.name
}

resource "aws_security_group" "runner" {
  name        = "github-runner"
  description = "GitHub runners: no inbound, HTTPS out"
  vpc_id      = var.vpc_id

  egress {
    description = "HTTPS to GitHub, AWS APIs and package mirrors"
    from_port   = 443
    to_port     = 443
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

resource "aws_launch_template" "runner" {
  name_prefix   = "github-runner-"
  image_id      = data.aws_ssm_parameter.al2023.value
  instance_type = var.instance_type

  instance_initiated_shutdown_behavior = "terminate"
  vpc_security_group_ids               = [aws_security_group.runner.id]

  iam_instance_profile {
    arn = aws_iam_instance_profile.runner.arn
  }

  metadata_options {
    http_tokens                 = "required"
    http_put_response_hop_limit = 1
  }

  block_device_mappings {
    device_name = "/dev/xvda"
    ebs {
      volume_size           = 30
      volume_type           = "gp3"
      encrypted             = true
      delete_on_termination = true
    }
  }

  user_data = base64encode(templatefile("${path.module}/start-runner.sh.tftpl", {
    github_repo     = var.github_repo
    runner_version  = var.runner_version
    token_parameter = var.token_parameter
    region          = var.region
    labels          = jsonencode(["self-hosted", "linux", "x64", "ec2"])
  }))

  tag_specifications {
    resource_type = "instance"
    tags          = { Name = "github-runner" }
  }
}

resource "aws_autoscaling_group" "runner" {
  name                = "github-runner"
  desired_capacity    = var.runner_count
  min_size            = var.runner_count
  max_size            = var.runner_count
  vpc_zone_identifier = var.private_subnet_ids

  launch_template {
    id      = aws_launch_template.runner.id
    version = "$Latest"
  }

  instance_refresh {
    strategy = "Rolling"
  }
}
