#!/usr/bin/env bash
# Point an ECS service at a new image: copy the current task definition,
# swap the image of the "shorty" container, register it, update the service
# and wait until it is stable. Needs CLUSTER, SERVICE and IMAGE.
set -euo pipefail

: "${CLUSTER:?}" "${SERVICE:?}" "${IMAGE:?}"

current=$(aws ecs describe-services --cluster "$CLUSTER" --services "$SERVICE" \
  --query 'services[0].taskDefinition' --output text)
echo "current task definition: $current"

aws ecs describe-task-definition --task-definition "$current" --query taskDefinition --output json |
  jq --arg image "$IMAGE" '
    .containerDefinitions |= map(if .name == "shorty" then .image = $image else . end)
    | del(.taskDefinitionArn, .revision, .status, .requiresAttributes, .compatibilities,
          .registeredAt, .registeredBy, .deregisteredAt)' > taskdef.json

new=$(aws ecs register-task-definition --cli-input-json file://taskdef.json \
  --query 'taskDefinition.taskDefinitionArn' --output text)
echo "new task definition: $new"

aws ecs update-service --cluster "$CLUSTER" --service "$SERVICE" --task-definition "$new" \
  --query 'service.deployments[0].id' --output text
aws ecs wait services-stable --cluster "$CLUSTER" --services "$SERVICE"
echo "deployed $IMAGE"
