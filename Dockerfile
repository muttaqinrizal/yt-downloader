# Stage 1: Build the Go application
FROM golang:1.22-alpine AS builder

# Set the working directory
WORKDIR /app

# Copy the go.mod file
COPY go.mod ./

# Download dependencies (if any)
RUN go mod download

# Copy the rest of the application code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o yt-downloader main.go

# Stage 2: Runtime environment
FROM alpine:latest

# Install runtime dependencies
# yt-dlp requires python3 and ffmpeg for merging formats
RUN apk add --no-cache \
    python3 \
    ffmpeg \
    ca-certificates \
    yt-dlp \
    bash

# Set the working directory
WORKDIR /app

# Copy the compiled binary from the builder stage
COPY --from=builder /app/yt-downloader .

# Copy static assets
COPY --from=builder /app/static ./static

# Create the downloads directory
RUN mkdir -p /app/downloads

# Expose the application port
EXPOSE 8080

# Run the application
ENTRYPOINT ["./yt-downloader"]
