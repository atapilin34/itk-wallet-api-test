# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /wallet-api ./cmd/server

# Runtime stage
FROM alpine:3.20

WORKDIR /app
RUN adduser -D -H appuser

COPY --from=builder /wallet-api /app/wallet-api
COPY config.env /app/config.env

USER appuser
EXPOSE 8080

ENV CONFIG_FILE=/app/config.env
CMD ["/app/wallet-api"]
