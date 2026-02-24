# Build stage — compile Go binary
FROM golang:alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build binary — use package directory path (not file path)
RUN go build -o main ./cmd/

# Production stage — minimal alpine image
FROM alpine:latest

RUN apk add --no-cache curl

WORKDIR /app

COPY --from=builder /app/main .

# Expose backend port
EXPOSE 8090

# Health check endpoint
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s \
    CMD curl -f http://localhost:8090/health || exit 1

CMD ["./main"]
