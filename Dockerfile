# syntax=docker/dockerfile:1

ARG GO_VERSION=1.25.1

FROM golang:${GO_VERSION}-bookworm AS builder
WORKDIR /src/douyin_demo

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/douyin_demo .

FROM debian:bookworm-slim AS runtime
WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates ffmpeg \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /out/douyin_demo /app/douyin_demo

RUN mkdir -p /src/douyin_demo/pkg/data/avatars /src/douyin_demo/pkg/data/videos /src/douyin_demo/pkg/data/covers

EXPOSE 8888
ENTRYPOINT ["/app/douyin_demo"]
