# Autoscaling an ECS service on CPU, memory and ALB request count

Code for the fenixara.com tutorial: https://fenixara.com/autoscaling-an-ecs-service-on-cpu-memory-and-alb-request-count/

ECS-4: terraform/ (scalable target, CPU/memory/ALBRequestCountPerTarget target tracking, ignore_changes example; validate only), go/taskprotect (task scale-in protection client, tested with a fake agent), go/load + cmd/loadgen (fixed-rate load generator).
Checked 2026-11-19: Terraform 1.17.1, AWS provider 6.73.0, Go 1.27.3.
  cd go && go vet ./... && go test -v ./...
  go run ./cmd/loadgen -url https://sho.example.com/golang -rps 300 -duration 15m
  cd terraform && terraform init -backend=false && terraform validate
