# Getting a shell inside a running Fargate task with ECS Exec

Code for the fenixara.com tutorial: https://fenixara.com/getting-a-shell-inside-a-running-fargate-task-with-ecs-exec/

# ECS-6: Getting a shell inside a running Fargate task with ECS Exec

Code for the fenixara.com post. Never applied to a real AWS account.

- `Dockerfile`: shorty's Dockerfile plus a `debug` stage (debian:trixie-slim, has sh, cat and script,
  which ECS Exec needs for a shell and for session logging). Build from the shorty source:
  `cd ../../../shorty && docker build -f ./Dockerfile --target debug -t shorty:main-debug .`
- `infra/app`: ECS-2's Terraform (deploying-a-go-api-to-ecs-fargate-behind-an-alb-with-terraform) plus
  `exec.tf` and an `enable_exec` variable (cluster exec logging, task role ssmmessages + logs, human policy,
  read-only root filesystem off and `-debug` image while exec is on, initProcessEnabled).

Checked 2026-11-19: Terraform 1.17.1, hashicorp/aws 6.73.0, `terraform fmt -check`, `terraform validate`,
`terraform test` (mock provider, 3 runs pass). Docker 29.8.2 (OrbStack): debug image built (157MB vs 25.6MB
distroless), `sh` not found in the distroless image.
