# A serverless API in Go with Lambda, API Gateway and DynamoDB

Code for the fenixara.com tutorial: https://fenixara.com/a-serverless-api-in-go-with-lambda-api-gateway-and-dynamodb/

AWS-5: shorty as one Lambda function (provided.al2023, arm64) behind an API Gateway HTTP API, DynamoDB table PK/SK (LINK#<code>/META).
Checked 2026-11-19: Go 1.27.3, aws-lambda-go v1.55.1, aws-sdk-go-v2 v1.48.0 (dynamodb v1.74.1), Terraform 1.17.1, AWS provider 6.73.0, archive 2.8.1, Lambda RIE v1.38.
  go vet ./... && go test ./...
  docker run -d --rm --name ddb -p 127.0.0.1:18011:8000 amazon/dynamodb-local:latest -jar DynamoDBLocal.jar -inMemory
  DDB_ENDPOINT=http://127.0.0.1:18011 go test -count=1 ./internal/store/
  GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -trimpath -ldflags="-s -w" -o build/bootstrap ./cmd/shorty-lambda
  (RIE run: see the post; events/*.json are HTTP API v2 sample events)
  cd terraform && terraform init -backend=false && terraform validate   # needs build/bootstrap for archive_file at plan time, not for validate
Env: TABLE_NAME, BASE_URL (empty = request domain), LOG_LEVEL, DDB_ENDPOINT (dynamodb-local only).
