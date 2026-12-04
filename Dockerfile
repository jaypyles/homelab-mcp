FROM golang:1.24-alpine AS builder

ENV GOTOOLCHAIN=auto

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/homelab-mcp ./cmd/homelab-mcp

FROM alpine:3.22

RUN apk add --no-cache ca-certificates curl \
    && addgroup -g 1000 -S app \
    && adduser -S -D -u 1000 -G app app

COPY --from=builder /out/homelab-mcp /usr/local/bin/homelab-mcp

ENV ADDR=:8080 \
    MCP_PATH=/mcp \
    INVENTORY_PATH=/inventory/media.yaml

EXPOSE 8080

USER app

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/usr/bin/curl", "-fsS", "http://127.0.0.1:8080/healthz"]

ENTRYPOINT ["/usr/local/bin/homelab-mcp"]