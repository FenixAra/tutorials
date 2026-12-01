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

variable "vpc_id" {
  type = string
}

variable "private_subnet_ids" {
  type        = list(string)
  description = "Private subnets with a NAT route, one per AZ"
}

variable "max_instances" {
  type    = number
  default = 10
}

locals {
  asg_name = "gitlab-runner-shorty-workers"
}

data "aws_caller_identity" "current" {}

data "aws_ssm_parameter" "al2023" {
  name = "/aws/service/ami-amazon-linux-latest/al2023-ami-kernel-default-x86_64"
}

# ---------- security groups ----------

resource "aws_security_group" "manager" {
  name        = "gitlab-runner-manager"
  description = "Runner manager, egress only"
  vpc_id      = var.vpc_id

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

resource "aws_security_group" "workers" {
  name        = "gitlab-runner-workers"
  description = "Job instances, SSH only from the manager"
  vpc_id      = var.vpc_id

  ingress {
    description     = "SSH from the runner manager"
    from_port       = 22
    to_port         = 22
    protocol        = "tcp"
    security_groups = [aws_security_group.manager.id]
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

# ---------- workers: launch template + ASG ----------

resource "aws_launch_template" "workers" {
  name_prefix            = "gitlab-runner-worker-"
  image_id               = data.aws_ssm_parameter.al2023.value
  vpc_security_group_ids = [aws_security_group.workers.id]

  user_data = base64encode(<<-EOT
    #!/bin/bash
    set -euo pipefail
    dnf install -y docker
    usermod -aG docker ec2-user
    systemctl enable --now docker
  EOT
  )

  metadata_options {
    http_tokens = "required"
  }

  block_device_mappings {
    device_name = "/dev/xvda"
    ebs {
      volume_size           = 40
      volume_type           = "gp3"
      encrypted             = true
      delete_on_termination = true
    }
  }

  tag_specifications {
    resource_type = "instance"
    tags = {
      Name = "gitlab-runner-worker"
    }
  }
}

resource "aws_autoscaling_group" "workers" {
  name                  = local.asg_name
  min_size              = 0
  max_size              = var.max_instances
  desired_capacity      = 0
  vpc_zone_identifier   = var.private_subnet_ids
  protect_from_scale_in = true
  suspended_processes   = ["AZRebalance"]

  mixed_instances_policy {
    instances_distribution {
      on_demand_base_capacity                  = 0
      on_demand_percentage_above_base_capacity = 0
      spot_allocation_strategy                 = "price-capacity-optimized"
    }

    launch_template {
      launch_template_specification {
        launch_template_id = aws_launch_template.workers.id
        version            = "$Latest"
      }
      override {
        instance_type = "c7i.large"
      }
      override {
        instance_type = "c6i.large"
      }
      override {
        instance_type = "m7i.large"
      }
    }
  }

  # The runner owns the size of this group. Without this, every
  # terraform apply would set it back to 0 and kill running jobs.
  lifecycle {
    ignore_changes = [desired_capacity]
  }
}

# ---------- manager: IAM + instance ----------

data "aws_iam_policy_document" "assume_ec2" {
  statement {
    actions = ["sts:AssumeRole"]
    principals {
      type        = "Service"
      identifiers = ["ec2.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "manager" {
  name               = "gitlab-runner-manager"
  assume_role_policy = data.aws_iam_policy_document.assume_ec2.json
}

resource "aws_iam_role_policy_attachment" "manager_ssm" {
  role       = aws_iam_role.manager.name
  policy_arn = "arn:aws:iam::aws:policy/AmazonSSMManagedInstanceCore"
}

# The policy from the fleeting-plugin-aws README, scoped to this ASG
data "aws_iam_policy_document" "fleeting" {
  statement {
    actions = [
      "autoscaling:SetDesiredCapacity",
      "autoscaling:SetInstanceProtection",
      "autoscaling:TerminateInstanceInAutoScalingGroup",
    ]
    resources = [aws_autoscaling_group.workers.arn]
  }

  statement {
    actions = [
      "autoscaling:DescribeAutoScalingGroups",
      "ec2:DescribeInstances",
      "ec2:DescribeSpotInstanceRequests",
    ]
    resources = ["*"]
  }

  statement {
    actions   = ["ec2-instance-connect:SendSSHPublicKey"]
    resources = ["arn:aws:ec2:${var.region}:${data.aws_caller_identity.current.account_id}:instance/*"]
    condition {
      test     = "StringEquals"
      variable = "ec2:ResourceTag/aws:autoscaling:groupName"
      values   = [local.asg_name]
    }
  }

  statement {
    actions   = ["ssm:GetParameter"]
    resources = ["arn:aws:ssm:${var.region}:${data.aws_caller_identity.current.account_id}:parameter/gitlab-runner/shorty/token"]
  }
}

resource "aws_iam_role_policy" "fleeting" {
  name   = "fleeting-plugin-aws"
  role   = aws_iam_role.manager.id
  policy = data.aws_iam_policy_document.fleeting.json
}

resource "aws_iam_instance_profile" "manager" {
  name = "gitlab-runner-manager"
  role = aws_iam_role.manager.name
}

resource "aws_instance" "manager" {
  ami                    = data.aws_ssm_parameter.al2023.value
  instance_type          = "t3.small"
  subnet_id              = var.private_subnet_ids[0]
  vpc_security_group_ids = [aws_security_group.manager.id]
  iam_instance_profile   = aws_iam_instance_profile.manager.name

  user_data = templatefile("${path.module}/manager_user_data.sh.tftpl", {
    region   = var.region
    asg_name = local.asg_name
  })
  user_data_replace_on_change = true

  metadata_options {
    http_tokens = "required"
  }

  tags = {
    Name = "gitlab-runner-manager"
  }

  lifecycle {
    ignore_changes = [ami]
  }
}

output "asg_name" {
  value = aws_autoscaling_group.workers.name
}
