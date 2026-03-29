# ── Build stage ───────────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Cache dependencies first (layer caching)
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build a statically linked binary — no runtime dependencies
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s" \
    -o enterprise-graph-hub \
    ./cmd/server

# ── Runtime stage ─────────────────────────────────────────────────────────────
# Distroless: no shell, no package manager — minimal attack surface
FROM gcr.io/distroless/static:nonroot

WORKDIR /app
COPY --from=builder /app/enterprise-graph-hub .

EXPOSE 8080

USER nonroot:nonroot
ENTRYPOINT ["/app/enterprise-graph-hub"]
