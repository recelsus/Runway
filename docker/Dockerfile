# syntax=docker/dockerfile:1

ARG GO_VERSION=1.23
ARG RUNTIME_IMAGE=debian:bookworm-slim

FROM golang:${GO_VERSION}-bookworm AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build \
    -trimpath \
    -ldflags "-s -w -X main.version=${VERSION}" \
    -o /out/runway ./cmd/runway

FROM ${RUNTIME_IMAGE} AS runtime
ENV DEBIAN_FRONTEND=noninteractive \
    RUNWAY_DATA_DIR=/data \
    PATH=/usr/local/bin:/usr/local/sbin:/usr/sbin:/usr/bin:/sbin:/bin
RUN apt-get update && apt-get install -y --no-install-recommends \
    bash \
    curl \
    ca-certificates \
    nodejs \
    npm \
    python3 \
    python3-pip \
    p7zip-full \
    unrar-free \
    unar \
    imagemagick && \
    rm -rf /var/lib/apt/lists/* && \
    mkdir -p /data /app
COPY --from=builder /out/runway /usr/local/bin/runway
WORKDIR /app
VOLUME ["/data"]
ENTRYPOINT ["/usr/local/bin/runway"]
