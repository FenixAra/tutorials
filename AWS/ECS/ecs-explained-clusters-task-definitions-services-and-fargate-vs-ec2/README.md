# ECS explained: clusters, task definitions, services, and Fargate vs EC2

Code for the fenixara.com tutorial: https://fenixara.com/ecs-explained-clusters-task-definitions-services-and-fargate-vs-ec2/

ECS-1: terraform/ (cluster, execution + task roles, task definition, service; validate only), taskcreds/ (Go test: SDK reads task role creds from a fake container credentials endpoint).
Checked 2026-11-19: Terraform 1.17.1, AWS provider 6.73.0, Go 1.27.3, aws-sdk-go-v2/config v1.33.20.
  cd taskcreds && go test -v ./...
  cd terraform && terraform init -backend=false && terraform validate
