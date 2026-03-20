# ============================================
# Incident Commander — Multi-Stage Dockerfile
# ============================================
# Stage 1: Development (with hot reload)
# Stage 2: Builder (compile binary)
# Stage 3: Production (minimal image)

# ── Stage 1: Development ──
FROM golang:1.22-alpine AS development

RUN apk add --no-cache git curl

# Install air for hot reload
RUN go install github.com/air-verse/air@latest

# Install migrate for database migrations
RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

WORKDIR /app

# Copy go mod files first (cache dependencies)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

EXPOSE 8080 9090

CMD ["air", "-c", ".air.toml"]


# ── Stage 2: Builder ──
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build with optimizations
# CGO_ENABLED=0 → static binary (no C dependencies)
# -ldflags → strip debug info + embed version
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -X main.version=${VERSION}" \
    -o /bin/incident-commander \
    ./cmd/server/main.go


# ── Stage 3: Production ──
FROM alpine:3.19 AS production

# Security: run as non-root user
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Install CA certificates (for HTTPS calls)
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Copy binary from builder
COPY --from=builder /bin/incident-commander .

# Copy migrations (for running in production)
COPY --from=builder /app/migrations ./migrations

# Use non-root user
USER appuser

EXPOSE 8080 9090

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

ENTRYPOINT ["./incident-commander"]