# Build stage
FROM golang:alpine AS builder

# Install build dependencies for CGO
RUN apk add --no-cache gcc musl-dev
ENV CGO_ENABLED=1

WORKDIR /app

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN go build -o /app/bin/forum ./cmd/forum

# Runtime stage
FROM alpine:latest

WORKDIR /app

# Copy compiled binary and UI assets
COPY --from=builder /app/bin/forum /app/forum
COPY --from=builder /app/ui /app/ui

# Prepare database directory with proper permissions
RUN mkdir -p /app/db

# Default runtime configuration
ENV PORT=8080 DB_PATH=/app/db/forum.db

EXPOSE 8080

ENTRYPOINT ["/app/forum"]
