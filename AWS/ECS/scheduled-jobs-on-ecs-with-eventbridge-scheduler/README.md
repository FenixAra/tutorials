# Scheduled jobs on ECS with EventBridge Scheduler

Code for the fenixara.com tutorial: https://fenixara.com/scheduled-jobs-on-ecs-with-eventbridge-scheduler/

# ECS-7: Scheduled jobs on ECS with EventBridge Scheduler

Code for the fenixara.com post. Never applied to a real AWS account.

- `shorty/`: copy of ../../../shorty plus `cmd/shorty/prune.go` (`shorty prune --older-than 2160h --batch 1000 --dry-run`):
  deletes never-clicked links older than the cutoff, in batches, logs one JSON line, exits 1 on error.
- `infra/app`: ECS-2's Terraform plus `scheduler.tf` (schedule group, scheduler role, DLQ, nightly cron
  in Asia/Kolkata, command override via input/containerOverrides, group "prune") and `alerts.tf`
  (EventBridge rule on ECS Task State Change for group prune: non-zero exit or TaskFailedToStart -> SNS;
  alarm on DLQ depth).

Checked 2026-11-19: go build/vet/test (Go 1.27.3); prune against postgres:18-alpine (2500 old unclicked rows
deleted in 3 batches, 10 old clicked and 10 new rows kept; --older-than 1h refused).
Terraform 1.17.1 + hashicorp/aws 6.73.0: fmt, validate, test (mock provider, 2 runs pass).
Not verified against AWS: that Scheduler resolves a task definition ARN without revision to the latest
ACTIVE revision (RunTask itself does), and the event pattern with $or (not run through test-event-pattern).
