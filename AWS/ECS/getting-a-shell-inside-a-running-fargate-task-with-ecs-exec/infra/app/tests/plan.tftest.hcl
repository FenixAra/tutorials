# Runs a plan against a mocked AWS provider: no credentials, nothing created.
#   terraform init -backend=false && terraform test

mock_provider "aws" {
  # Mocked data sources return random strings, and a random string is not a
  # JSON policy. Every policy document gets a valid empty one instead.
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }

  override_data {
    target = data.aws_availability_zones.available
    values = { names = ["ap-south-1a", "ap-south-1b", "ap-south-1c"] }
  }
  override_data {
    target = data.aws_caller_identity.current
    values = { account_id = "111122223333" }
  }
  override_data {
    target = data.aws_ecr_repository.shorty
    values = { repository_url = "111122223333.dkr.ecr.ap-south-1.amazonaws.com/shorty" }
  }
  override_data {
    target = data.aws_route53_zone.main
    values = { zone_id = "Z0000000000EXAMPLE" }
  }
}

# The real provider knows the validation domain names at plan time; the mock
# doesn't, so give it what AWS would return.
override_resource {
  target          = aws_acm_certificate.shorty
  override_during = plan
  values = {
    arn = "arn:aws:acm:ap-south-1:111122223333:certificate/00000000-0000-0000-0000-000000000000"
    domain_validation_options = [{
      domain_name           = "s.example.com"
      resource_record_name  = "_x1.s.example.com."
      resource_record_type  = "CNAME"
      resource_record_value = "_x2.acm-validations.aws."
    }]
  }
}

run "plan" {
  command = plan

  assert {
    condition     = length(aws_subnet.public) == 2
    error_message = "want two public subnets in two AZs"
  }

  assert {
    condition     = aws_lb_target_group.shorty.health_check[0].path == "/readyz"
    error_message = "the ALB must check /readyz, not /healthz"
  }

  assert {
    condition     = jsondecode(aws_ecs_task_definition.shorty.container_definitions)[0].image == "111122223333.dkr.ecr.ap-south-1.amazonaws.com/shorty:main"
    error_message = "unexpected image"
  }

  assert {
    condition     = jsondecode(aws_ecs_task_definition.shorty.container_definitions)[0].secrets[0].valueFrom == "arn:aws:ssm:ap-south-1:111122223333:parameter/shorty/prod/database_url"
    error_message = "DATABASE_URL must come from SSM"
  }

  assert {
    condition     = aws_ecs_service.shorty.deployment_circuit_breaker[0].rollback
    error_message = "circuit breaker rollback must be on"
  }
}

run "exec_off_by_default" {
  command = plan

  assert {
    condition     = aws_ecs_service.shorty.enable_execute_command == false
    error_message = "ECS Exec must be off unless asked for"
  }

  assert {
    condition     = jsondecode(aws_ecs_task_definition.shorty.container_definitions)[0].readonlyRootFilesystem == true
    error_message = "read-only root filesystem must stay on when exec is off"
  }
}

run "exec_on" {
  command = plan

  variables {
    enable_exec = true
  }

  assert {
    condition     = aws_ecs_service.shorty.enable_execute_command
    error_message = "enable_execute_command should follow enable_exec"
  }

  assert {
    condition     = jsondecode(aws_ecs_task_definition.shorty.container_definitions)[0].readonlyRootFilesystem == false
    error_message = "ECS Exec does not work with a read-only root filesystem"
  }

  assert {
    condition     = endswith(jsondecode(aws_ecs_task_definition.shorty.container_definitions)[0].image, ":main-debug")
    error_message = "exec needs the -debug image"
  }

  assert {
    condition     = length(aws_iam_role_policy.task_exec) == 1
    error_message = "task role needs the ssmmessages permissions"
  }

  assert {
    condition     = aws_ecs_cluster.main.configuration[0].execute_command_configuration[0].logging == "OVERRIDE"
    error_message = "sessions must be logged to our own log group"
  }
}
