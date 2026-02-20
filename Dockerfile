# Stage 1: Build
FROM golang:1.23-alpine AS builder

# Install build dependencies for CGO
RUN apk add --no-cache gcc musl-dev

WORKDIR /app

# Copy go.mod and go.sum and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
# CGO_ENABLED=1 is required for webp library
RUN CGO_ENABLED=1 GOOS=linux go build -o /image-server ./cmd/server/main.go

# Stage 2: Run
FROM alpine:latest

# Install runtime dependencies if any
RUN apk add --no-cache ca-certificates

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /image-server .

# Expose port 8080
EXPOSE 8080

# Environment variables
ENV GIN_MODE=release

# Run the server
CMD ["./image-server"]
