# Dockerfile for backend (multi‑stage)

# Build stage
FROM golang:1.22 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /usr/local/bin/app ./cmd/main.go

# Runtime stage
FROM alpine:latest
WORKDIR /app
COPY --from=builder /usr/local/bin/app .
COPY --from=builder /app/.env.example . 
EXPOSE 8080
CMD ["/app/app"]
