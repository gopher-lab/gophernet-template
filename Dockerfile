# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /build

# Install build dependencies
RUN apk add --no-cache git

# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY operator.go .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build \
    -a -installsuffix cgo \
    -o gophernet-operator \
    operator.go

# Final stage - minimal image
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add \
    ca-certificates \
    bash \
    curl \
    jq \
    tzdata

# Install gopherd CLI for chain interactions
# Note: In production, you'd download the actual gopherd binary
# RUN wget https://github.com/gopher/releases/download/latest/gopherd-linux-amd64 -O /usr/local/bin/gopherd && \
#     chmod +x /usr/local/bin/gopherd

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/gophernet-operator .

# Copy configuration and scripts
COPY config.yml .
COPY init.sh .

# Make scripts executable
RUN chmod +x init.sh gophernet-operator

# Create necessary directories
RUN mkdir -p /app/data /app/logs

# Expose service ports
# 8080 - Main service API
# 8081 - Health check endpoint
# 9090 - Prometheus metrics
EXPOSE 8080 8081 9090

# Set environment variables
ENV GOPHERNET_CONFIG=/app/config.yml
ENV GOPHERNET_DATA=/app/data
ENV GOPHERNET_LOGS=/app/logs

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

# Run the operator
CMD ["./gophernet-operator"]
