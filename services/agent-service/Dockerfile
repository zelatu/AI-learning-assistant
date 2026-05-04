FROM golang:1.24 AS builder

WORKDIR /app

COPY go.work go.work.sum ./
COPY services ./services
COPY proto ./proto

WORKDIR /app/services/agent-service
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/agent-service ./cmd/agent-service

FROM debian:bookworm-slim

WORKDIR /app
COPY --from=builder /bin/agent-service /usr/local/bin/agent-service

EXPOSE 9093

CMD ["agent-service"]
