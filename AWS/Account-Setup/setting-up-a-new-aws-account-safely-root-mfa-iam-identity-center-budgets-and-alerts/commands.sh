#!/bin/bash
# NOT meant to be run top to bottom. These are the commands from the post,
# kept here so verify_cli.py can check them offline. Placeholders everywhere.
exit 1

# Who am I
aws sts get-caller-identity

# Root: MFA on, no access keys (1 and 0 is what you want)
aws iam get-account-summary \
  --query 'SummaryMap.{RootMFA:AccountMFAEnabled,RootAccessKeys:AccountAccessKeysPresent}'

# Organization (needed for Identity Center to give access to AWS accounts)
aws organizations create-organization --feature-set ALL

# Identity Center, after enabling it in the console
aws sso-admin list-instances

aws identitystore create-user \
  --identity-store-id d-1234567890 \
  --user-name me \
  --display-name "Me" \
  --name GivenName=Me,FamilyName=Example \
  --emails Value=me@example.com,Type=work,Primary=true

aws sso-admin create-permission-set \
  --instance-arn arn:aws:sso:::instance/ssoins-1234567890abcdef \
  --name AdministratorAccess \
  --session-duration PT4H

aws sso-admin attach-managed-policy-to-permission-set \
  --instance-arn arn:aws:sso:::instance/ssoins-1234567890abcdef \
  --permission-set-arn arn:aws:sso:::permissionSet/ssoins-1234567890abcdef/ps-1234567890abcdef \
  --managed-policy-arn arn:aws:iam::aws:policy/AdministratorAccess

aws sso-admin create-account-assignment \
  --instance-arn arn:aws:sso:::instance/ssoins-1234567890abcdef \
  --target-id 111122223333 \
  --target-type AWS_ACCOUNT \
  --permission-set-arn arn:aws:sso:::permissionSet/ssoins-1234567890abcdef/ps-1234567890abcdef \
  --principal-type USER \
  --principal-id 11111111-2222-3333-4444-555555555555

aws configure sso
aws sso login --profile admin

# Budgets
aws budgets create-budget \
  --account-id 111122223333 \
  --budget file://budget.json \
  --notifications-with-subscribers file://notifications.json

aws budgets describe-budgets --account-id 111122223333

# CloudTrail
aws s3api create-bucket \
  --bucket example-trail-111122223333 \
  --region ap-south-1 \
  --create-bucket-configuration LocationConstraint=ap-south-1

aws s3api put-public-access-block \
  --bucket example-trail-111122223333 \
  --public-access-block-configuration BlockPublicAcls=true,IgnorePublicAcls=true,BlockPublicPolicy=true,RestrictPublicBuckets=true

aws s3api put-bucket-policy \
  --bucket example-trail-111122223333 \
  --policy file://cloudtrail-bucket-policy.json

aws cloudtrail create-trail \
  --name management-events \
  --s3-bucket-name example-trail-111122223333 \
  --is-multi-region-trail \
  --enable-log-file-validation

aws cloudtrail start-logging --name management-events
aws cloudtrail get-trail-status --name management-events --query IsLogging

# Small account-wide defaults
aws s3control put-public-access-block \
  --account-id 111122223333 \
  --public-access-block-configuration BlockPublicAcls=true,IgnorePublicAcls=true,BlockPublicPolicy=true,RestrictPublicBuckets=true

aws ec2 enable-ebs-encryption-by-default --region ap-south-1

aws account put-alternate-contact \
  --alternate-contact-type SECURITY \
  --email-address security@example.com \
  --name "Security contact" \
  --phone-number "+91-00000-00000" \
  --title "Owner"
