# ==========================================
# Stage 1 - Build Go Application
# ==========================================

FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install required packages
RUN apk add --no-cache git ca-certificates

# Copy dependency files
COPY go.mod go.sum ./

# Download Go dependencies
RUN go mod download

# Copy complete project
COPY . .

# Build application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o server .


# ==========================================
# Stage 2 - Production Image
# ==========================================

FROM alpine:latest

WORKDIR /app

# Install CA certificates
RUN apk --no-cache add ca-certificates

# Copy compiled application
COPY --from=builder /app/server .

# Application port
EXPOSE 8080

# Start application
CMD ["./server"]