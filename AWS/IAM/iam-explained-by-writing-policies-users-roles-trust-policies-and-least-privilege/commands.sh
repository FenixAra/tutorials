#!/bin/bash
# NOT meant to be run top to bottom. The commands from the post, kept so
# verify_cli.py can check them offline. Placeholders everywhere.
exit 1

# A role for the app, trusted by ECS tasks
aws iam create-role \
  --role-name shorty-app \
  --assume-role-policy-document file://policies/trust-ecs-tasks.json

aws iam create-policy \
  --policy-name shorty-app \
  --policy-document file://policies/shorty-app.json

aws iam attach-role-policy \
  --role-name shorty-app \
  --policy-arn arn:aws:iam::111122223333:policy/shorty-app

aws iam put-role-policy \
  --role-name shorty-app \
  --policy-name never-delete-exports \
  --policy-document file://policies/deny-delete.json

# A role humans can assume: only the Identity Center admin role may assume it
aws iam create-role \
  --role-name shorty-debug \
  --assume-role-policy-document file://policies/trust-sso-admins.json \
  --max-session-duration 3600

# Variant for IAM users with an MFA device (see policies/trust-iam-users-with-mfa.json)
aws iam update-assume-role-policy \
  --role-name shorty-debug \
  --policy-document file://policies/trust-iam-users-with-mfa.json

aws iam attach-role-policy \
  --role-name shorty-debug \
  --policy-arn arn:aws:iam::111122223333:policy/shorty-app

aws sts assume-role \
  --role-arn arn:aws:iam::111122223333:role/shorty-debug \
  --role-session-name me-debugging \
  --profile admin

# IAM user with MFA variant
aws sts assume-role \
  --role-arn arn:aws:iam::111122223333:role/shorty-debug \
  --role-session-name me-debugging \
  --serial-number arn:aws:iam::111122223333:mfa/me \
  --token-code 123456

aws sts get-caller-identity --profile shorty-debug

# Simulator
aws iam simulate-principal-policy \
  --policy-source-arn arn:aws:iam::111122223333:role/shorty-app \
  --action-names s3:GetObject s3:PutObject s3:DeleteObject \
  --resource-arns arn:aws:s3:::example-shorty-exports/links/2026-11.csv \
  --query 'EvaluationResults[].[EvalActionName,EvalDecision]' \
  --output table

aws iam simulate-custom-policy \
  --policy-input-list file://policies/shorty-app.json \
  --action-names ssm:GetParameter ssm:PutParameter \
  --resource-arns arn:aws:ssm:ap-south-1:111122223333:parameter/shorty/database-url \
  --query 'EvaluationResults[].[EvalActionName,EvalDecision]' \
  --output table

# Access Analyzer
aws accessanalyzer validate-policy \
  --policy-type IDENTITY_POLICY \
  --policy-document file://policies/shorty-app.json

aws accessanalyzer validate-policy \
  --policy-type RESOURCE_POLICY \
  --validate-policy-resource-type AWS::IAM::AssumeRolePolicyDocument \
  --policy-document file://policies/trust-ecs-tasks.json

aws accessanalyzer create-analyzer \
  --analyzer-name unused-access \
  --type ACCOUNT_UNUSED_ACCESS \
  --configuration '{"unusedAccess": {"unusedAccessAge": 90}}'

aws accessanalyzer list-findings-v2 \
  --analyzer-arn arn:aws:access-analyzer:ap-south-1:111122223333:analyzer/unused-access

aws accessanalyzer start-policy-generation \
  --policy-generation-details principalArn=arn:aws:iam::111122223333:role/shorty-app \
  --cloud-trail-details file://cloudtrail-details.json

aws accessanalyzer get-generated-policy --job-id 11111111-2222-3333-4444-555555555555
