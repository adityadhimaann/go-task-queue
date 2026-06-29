# Stage 1: Build
FROM golang:1.21-alpine AS builder

# Install build dependencies for CGO (required by go-sqlite3)
RUN apk add --no-cache gcc musl-dev

WORKDIR /app

# Copy the go module files
COPY go.mod ./
# If go.sum exists, it will be copied by the full copy below

# Copy the rest of the source code
COPY . .

# Download dependencies and build the binary
# CGO_ENABLED=1 is required for SQLite
RUN go mod tidy && \
    CGO_ENABLED=1 GOOS=linux go build -o /app/task-queue cmd/server/main.go

# Stage 2: Run
FROM alpine:latest

WORKDIR /app

# Copy the binary from the builder stage
COPY --from=builder /app/task-queue .

# Expose the API port
EXPOSE 8080

# Command to run
CMD ["./task-queue"]
