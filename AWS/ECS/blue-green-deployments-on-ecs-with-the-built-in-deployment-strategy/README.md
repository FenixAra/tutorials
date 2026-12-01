# Blue/green deployments on ECS with the built-in deployment strategy

Code for the fenixara.com tutorial: https://fenixara.com/blue-green-deployments-on-ecs-with-the-built-in-deployment-strategy/

ECS-5: terraform/ (blue/green target groups, weighted production + header test listener rules, infra + hook roles, 5xx alarm, service with BLUE_GREEN; validate only), hook/ (Go Lambda lifecycle hook that smoke tests green via the test rule; tests use the AWS docs sample payloads).
Checked 2026-11-19 against AWS docs: Terraform 1.17.1, AWS provider 6.73.0, Go 1.27.3, aws-lambda-go v1.55.1.
  cd hook && go test -v ./... && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o bootstrap ./cmd/smoke-hook
  cd terraform && terraform init -backend=false && terraform validate
