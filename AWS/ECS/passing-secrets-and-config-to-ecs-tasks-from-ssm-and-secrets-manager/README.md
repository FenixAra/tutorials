# Passing secrets and config to ECS tasks from SSM and Secrets Manager

Code for the fenixara.com tutorial: https://fenixara.com/passing-secrets-and-config-to-ecs-tasks-from-ssm-and-secrets-manager/

ECS-3: terraform/ (SSM params, secret, task def with environment + secrets, execution role policy, ssm/secretsmanager interface endpoints; validate only), ecssecrets/ (Go CLI: warns on secret-looking environment values, prints the execution role policy).
Checked 2026-11-19: Terraform 1.17.1, AWS provider 6.73.0, Go 1.27.3.
  cd ecssecrets && go test -v ./... && go run . testdata/taskdef.json
  cd terraform && terraform init -backend=false && terraform validate
