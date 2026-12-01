FROM golang:latest AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY *.go ./
RUN go build -o main main.go

FROM alpine:latest AS runtime

WORKDIR /app

COPY --from=builder /app/main .

EXPOSE 8080

CMD ["chmod", "+x", "main"]
CMD ["./main"]
