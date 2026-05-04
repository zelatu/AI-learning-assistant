FROM golang:1.24 AS builder

WORKDIR /app

COPY go.work go.work.sum ./
COPY services ./services
COPY proto ./proto

WORKDIR /app/services/knowledge-service
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/knowledge-service ./cmd/knowledge-service

FROM debian:bookworm-slim

WORKDIR /app
COPY --from=builder /bin/knowledge-service /usr/local/bin/knowledge-service

EXPOSE 9092

CMD ["knowledge-service"]
