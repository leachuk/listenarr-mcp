# syntax=docker/dockerfile:1

# ---------- build stage ----------
FROM golang:1.26-alpine AS build

# Never silently fetch a different toolchain than the image ships (reproducibility).
ENV GOTOOLCHAIN=local
WORKDIR /src

# Download dependencies first for better layer caching.
COPY go.mod go.sum ./
RUN go mod download

# Build a static binary. VERSION is injected into the server's version string.
COPY . .
ARG VERSION=docker
ARG TARGETOS=linux
ARG TARGETARCH=amd64
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath \
      -ldflags="-s -w -X listenarr-mcp/internal/server.version=${VERSION}" \
      -o /out/listenarr-mcp .

# ---------- runtime stage ----------
FROM alpine:3.23

# ca-certificates: required if Listenarr is reached over HTTPS.
# wget (busybox) backs the healthcheck below.
RUN apk add --no-cache ca-certificates \
 && addgroup -S listenarr \
 && adduser -S -G listenarr listenarr

COPY --from=build /out/listenarr-mcp /usr/local/bin/listenarr-mcp

# OCI metadata (CI augments these via docker/metadata-action labels).
ARG VERSION=docker
ARG REVISION=unknown
LABEL org.opencontainers.image.title="listenarr-mcp" \
      org.opencontainers.image.description="Model Context Protocol server for Listenarr audiobook management" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${REVISION}"

USER listenarr

# Streamable HTTP transport listens here (see CMD).
EXPOSE 8080

# Liveness probe: /health needs no auth and only reports that the HTTP listener
# is up (it does NOT check Listenarr connectivity — use the listenarr_system
# ping tool for that). Valid only in HTTP mode; for stdio runs start the
# container with `--no-healthcheck`.
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/health >/dev/null 2>&1 || exit 1

# Defaults to Streamable HTTP on all interfaces. A bearer token is REQUIRED for
# non-localhost binds, so append `--http-token <secret>`:
#
#   docker run -p 8080:8080 \
#     -e LISTENARR_URL=http://listenarr:4545 \
#     -e LISTENARR_API_KEY=your_api_key \
#     listenarr-mcp --http --addr 0.0.0.0:8080 --http-token secret
#
# For stdio transport instead, override the command and disable the healthcheck:
#
#   docker run -i --rm --no-healthcheck -e LISTENARR_API_KEY=... listenarr-mcp
#
# Listenarr config comes from env vars: LISTENARR_URL, LISTENARR_API_KEY (required).
ENTRYPOINT ["/usr/local/bin/listenarr-mcp"]
CMD ["--http", "--addr", "0.0.0.0:8080"]
