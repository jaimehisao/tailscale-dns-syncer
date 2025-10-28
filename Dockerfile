# --- Build Stage ---
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy the Go module files and download dependencies.
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code.
COPY . .

# Build the application, creating a statically linked executable.
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o tailscale-cloudflare-dns .

# --- Final Stage ---
FROM alpine:latest

WORKDIR /root/

# Copy the compiled executable from the builder stage.
COPY --from=builder /app/tailscale-cloudflare-dns .

# The application is configured via environment variables, so we don't need
# a config file.

# Set the entrypoint for the container.
ENTRYPOINT ["./tailscale-cloudflare-dns"]
