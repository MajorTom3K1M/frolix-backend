# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install dependencies for building
RUN apk add --no-cache git

# Copy go workspace files
COPY go.work go.work.sum ./

# Copy all necessary modules
COPY pkg/ pkg/
COPY api/ api/
COPY services/game-service/ services/game-service/

# Download dependencies
RUN go mod download

# Build the application
WORKDIR /app/services/game-service
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/services/game-service/main .

# Copy migration files
COPY --from=builder /app/services/game-service/migrations ./migrations/

# Expose port
EXPOSE 9002

# Command to run
CMD ["./main"]