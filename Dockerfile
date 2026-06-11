# Stage 1: Build the Go binary
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copy dependency files and vendored dependencies first to leverage Docker layer caching
COPY go.mod go.sum ./
COPY vendor/ ./vendor/

# Copy the entire source code
COPY . .

# Build a statically linked binary with no CGO dependency using vendored dependencies
RUN CGO_ENABLED=0 go build -mod=vendor -ldflags="-s -w" -o /bin/api ./cmd/api

# Stage 2: Minimal runtime image
FROM alpine:3.21

# ca-certificates is needed for HTTPS calls to external APIs (Open-Meteo)
RUN apk add --no-cache ca-certificates-bundle

COPY --from=builder /bin/api /bin/api

EXPOSE 8080

ENTRYPOINT ["/bin/api"]
