terraform {
  required_version = ">= 1.11"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
    archive = {
      source  = "hashicorp/archive"
      version = "~> 2.8"
    }
  }
}

provider "aws" {
  region = "ap-south-1"
}

locals {
  name = "shorty"
}

# ---------- DynamoDB ----------

resource "aws_dynamodb_table" "shorty" {
  name         = local.name
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "PK"
  range_key    = "SK"

  attribute {
    name = "PK"
    type = "S"
  }
  attribute {
    name = "SK"
    type = "S"
  }

  point_in_time_recovery {
    enabled = true
  }
}

# ---------- Lambda ----------

# build/bootstrap comes from:
#   GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o build/bootstrap ./cmd/shorty-lambda
data "archive_file" "shorty" {
  type        = "zip"
  source_file = "${path.module}/../build/bootstrap"
  output_path = "${path.module}/../build/shorty.zip"
}

resource "aws_iam_role" "lambda" {
  name = "${local.name}-lambda"
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Service = "lambda.amazonaws.com" }
      Action    = "sts:AssumeRole"
    }]
  })
}

resource "aws_iam_role_policy" "lambda" {
  name = "shorty-table-and-logs"
  role = aws_iam_role.lambda.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect   = "Allow"
        Action   = ["dynamodb:GetItem", "dynamodb:PutItem", "dynamodb:UpdateItem", "dynamodb:DeleteItem"]
        Resource = aws_dynamodb_table.shorty.arn
      },
      {
        Effect   = "Allow"
        Action   = ["logs:CreateLogStream", "logs:PutLogEvents"]
        Resource = "${aws_cloudwatch_log_group.lambda.arn}:*"
      }
    ]
  })
}

resource "aws_cloudwatch_log_group" "lambda" {
  name              = "/aws/lambda/${local.name}"
  retention_in_days = 14
}

resource "aws_lambda_function" "shorty" {
  function_name    = local.name
  role             = aws_iam_role.lambda.arn
  runtime          = "provided.al2023"
  handler          = "bootstrap"
  architectures    = ["arm64"]
  filename         = data.archive_file.shorty.output_path
  source_code_hash = data.archive_file.shorty.output_base64sha256
  memory_size      = 256
  timeout          = 5

  environment {
    variables = {
      TABLE_NAME = aws_dynamodb_table.shorty.name
      BASE_URL   = aws_apigatewayv2_api.shorty.api_endpoint
      LOG_LEVEL  = "info"
    }
  }

  logging_config {
    log_format = "Text"
    log_group  = aws_cloudwatch_log_group.lambda.name
  }
}

# ---------- API Gateway HTTP API ----------

resource "aws_apigatewayv2_api" "shorty" {
  name          = local.name
  protocol_type = "HTTP"
}

resource "aws_apigatewayv2_integration" "shorty" {
  api_id                 = aws_apigatewayv2_api.shorty.id
  integration_type       = "AWS_PROXY"
  integration_uri        = aws_lambda_function.shorty.invoke_arn
  payload_format_version = "2.0"
}

resource "aws_apigatewayv2_route" "shorty" {
  for_each = toset([
    "GET /healthz",
    "POST /links",
    "GET /links/{code}",
    "DELETE /links/{code}",
    "GET /{code}",
  ])
  api_id    = aws_apigatewayv2_api.shorty.id
  route_key = each.value
  target    = "integrations/${aws_apigatewayv2_integration.shorty.id}"
}

resource "aws_apigatewayv2_stage" "default" {
  api_id      = aws_apigatewayv2_api.shorty.id
  name        = "$default"
  auto_deploy = true

  default_route_settings {
    throttling_burst_limit = 100
    throttling_rate_limit  = 50
  }
}

resource "aws_lambda_permission" "apigw" {
  statement_id  = "AllowHttpApiInvoke"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.shorty.function_name
  principal     = "apigateway.amazonaws.com"
  source_arn    = "${aws_apigatewayv2_api.shorty.execution_arn}/*/*"
}

output "api_url" {
  value = aws_apigatewayv2_api.shorty.api_endpoint
}
