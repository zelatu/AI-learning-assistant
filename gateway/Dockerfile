FROM golang:1.24 AS builder

WORKDIR /app

COPY go.work go.work.sum ./
COPY gateway ./gateway
COPY proto ./proto

WORKDIR /app/gateway
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/gateway ./cmd/gateway

FROM debian:bookworm-slim

WORKDIR /app
COPY --from=builder /bin/gateway /usr/local/bin/gateway

EXPOSE 8080

CMD ["gateway"]
