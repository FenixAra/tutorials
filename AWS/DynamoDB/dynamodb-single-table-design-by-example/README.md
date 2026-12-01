# DynamoDB single-table design by example

Code for the fenixara.com tutorial: https://fenixara.com/dynamodb-single-table-design-by-example/

Run: docker run -d --name ddbtut -p 127.0.0.1:18000:8000 amazon/dynamodb-local:latest -jar DynamoDBLocal.jar -inMemory
     DDB_ENDPOINT=http://127.0.0.1:18000 go run .
Checked 2026-11-19: dynamodb-local 3.3.2, aws-sdk-go-v2 v1.48.0, service/dynamodb v1.74.1, Go 1.27.3.
