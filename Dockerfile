FROM golang:1.21-alpine AS builder

# Set working directory
WORKDIR /app

# Install git (needed for some Go modules)
RUN apk add --no-cache git

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN mkdir -p build && CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o build/url-shortener .

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

# Create non-root user
RUN addgroup -g 1001 appgroup && adduser -u 1001 -G appgroup -s /bin/sh -D appuser

WORKDIR /app

# Copy the binary from builder stage
COPY --from=builder /app/build/url-shortener .
COPY --from=builder /app/etc ./etc
COPY --from=builder /app/web ./web

# Change ownership to non-root user
RUN chown -R appuser:appgroup /app

# Switch to non-root user
USER appuser

# Expose ports
EXPOSE 8888 3000

# Command to run the application
CMD ["./url-shortener"]
