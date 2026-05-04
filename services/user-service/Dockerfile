FROM golang:1.24 AS builder

WORKDIR /app

COPY go.work go.work.sum ./
COPY services ./services
COPY proto ./proto

WORKDIR /app/services/user-service
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/user-service ./cmd/user-service

FROM debian:bookworm-slim

WORKDIR /app
COPY --from=builder /bin/user-service /usr/local/bin/user-service

EXPOSE 9091

CMD ["user-service"]
