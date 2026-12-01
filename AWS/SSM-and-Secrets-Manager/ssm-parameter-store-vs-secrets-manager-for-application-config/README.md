# SSM Parameter Store vs Secrets Manager for application config

Code for the fenixara.com tutorial: https://fenixara.com/ssm-parameter-store-vs-secrets-manager-for-application-config/

Checked 2026-11-19: go test in goconfig/ against an httptest fake (ssm v1.83.0, secretsmanager v1.51.0); terraform validate in terraform/ (provider 6.73.0). Nothing applied.
