# --- Stage 1: Builder ---
FROM golang:1.24-alpine AS builder
WORKDIR /app

# Install build tools
RUN apk add --no-cache git make

# Copy dependencies first (better caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build Master and Agent binaries
# We disable CGO for a purely static binary (easier for Alpine)
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/cloudsync-master ./master/cmd/server/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/cloudsync-agent ./agent/cmd/agent/main.go

# --- Stage 2: Runtime ---
FROM alpine:latest
WORKDIR /app

# Install curl for healthchecks and testing uploads
RUN apk --no-cache add curl

# Copy binaries from the builder stage
COPY --from=builder /bin/cloudsync-master /app/master
COPY --from=builder /bin/cloudsync-agent /app/agent

# Create necessary data directories
RUN mkdir -p /data/metadata /data/storage

# Default entrypoint (can be overridden by docker-compose)
CMD ["/app/master"]
