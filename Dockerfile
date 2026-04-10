# Stage 1: Builder — compile the Go binary
FROM golang:1.25-alpine AS builder
WORKDIR /app

# Install CA certificates (needed for outgoing HTTPS calls)
RUN apk --no-cache add ca-certificates git

# Copy dependency files first (better layer caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
# CGO_ENABLED=0 produces a static binary (no glibc dependency)
# -trimpath removes local file system paths from the binary (security)
# -ldflags "-s -w" strips debug info (smaller binary)
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/server ./cmd/main.go


# Stage 2: Runtime — minimal image
FROM alpine:3.21
WORKDIR /app

# Install tini for proper PID 1 signal handling (SIGTERM forwarding)
RUN apk --no-cache add ca-certificates tini

# Create non-root user for security
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# Copy binary from builder
COPY --from=builder /app/server .

# Switch to non-root user
USER appuser

# gRPC port and HTTP port
EXPOSE 8262 8263

# HEALTHCHECK — Docker can verify the service is alive
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8263/health || exit 1

# Use tini as entrypoint for proper signal handling (PID 1 problem)
ENTRYPOINT ["tini", "--"]
CMD ["./server"]
