# Service-to-service calls on ECS with Service Connect

Code for the fenixara.com tutorial: https://fenixara.com/service-to-service-calls-on-ecs-with-service-connect/

# ECS-8: Service-to-service calls on ECS with Service Connect

Code for the fenixara.com post. Never applied to a real AWS account.

- `infra/app`: ECS-2's Terraform plus `service_connect.tf` (HTTP namespace "shorty", Redis as an ECS service
  reachable as redis:6379, security groups) and changes in `ecs.tf` (cluster service_connect_defaults, shorty
  port mapping named "http" with appProtocol http, REDIS_URL=redis://redis:6379/0, task 512 CPU / 1024 MB
  for the proxy, service_connect_configuration exposing shorty:8080, depends_on redis service).
- `infra/alt-cloudmap`: the Cloud Map DNS (service_registries) way, for comparison. validate only.

Checked 2026-11-19: Terraform 1.17.1 + hashicorp/aws 6.73.0, fmt, validate, test (mock provider, 2 runs pass).
