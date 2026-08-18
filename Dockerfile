# Dockerfile to build Go app

# stage 1: build
FROM golang:1.22 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/app ./cmd/main.go

# stage 2: run
FROM alpine:latest
WORKDIR /app
COPY --from=builder /bin/app /usr/local/bin/app
EXPOSE 8080
CMD ["/usr/local/bin/app"]
