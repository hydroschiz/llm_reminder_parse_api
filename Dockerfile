# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Enable toolchain auto-download for newer Go versions
ENV GOTOOLCHAIN=auto

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o /llm_api ./cmd/main.go

# Final stage
FROM alpine:3.19

WORKDIR /app

# Copy binary from builder
COPY --from=builder /llm_api .

# Copy config files
COPY config/ ./config/

# Expose port
EXPOSE 8080

# Run the application
CMD ["./llm_api"]
