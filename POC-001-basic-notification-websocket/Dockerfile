# syntax=docker/dockerfile:1

# ============================================================
# POC-001 — Notification Server
# Multi-stage build: tách build khỏi runtime → image nhỏ, an toàn.
# Version pin theo Decision 7/8 (xác nhận 2026-07-06):
#   - Build:   golang:1.26.4-alpine  (Go stable mới nhất)
#   - Runtime: alpine:3.24.1         (Alpine stable mới nhất)
# Dependency được vendor (vendor/) → build hermetic, không cần
# network/proxy trong lúc build.
# ============================================================

# ---------- Stage 1: Build ----------
FROM golang:1.26.4-alpine AS build

WORKDIR /src

COPY . .

# -mod=vendor: dùng dependency đã vendor, build tái lập 100%.
# Binary static (CGO_ENABLED=0), bỏ debug symbol cho gọn.
RUN CGO_ENABLED=0 go build -mod=vendor -trimpath -ldflags="-s -w" \
    -o /out/server ./cmd/server

# ---------- Stage 2: Runtime ----------
FROM alpine:3.24.1

# Chạy non-root — best practice bảo mật
RUN adduser -D -H app
USER app

WORKDIR /app

COPY --from=build /out/server /usr/local/bin/server
# Client demo được serve tĩnh bởi chính server (GET /)
COPY --from=build /src/client ./client

# Externalized configuration (07-api-design, mục 6)
ENV PORT=8080
EXPOSE 8080

ENTRYPOINT ["server"]
