# syntax=docker/dockerfile:1

# ============================================================
# POC-003 — Hybrid Push/Pull Notification Server
# Multi-stage build (kế thừa POC-001/002, Decision 7/8):
#   - Build:   golang:1.26.4-alpine  (Go stable mới nhất, 2026-07-06)
#   - Runtime: alpine:3.24.1         (Alpine stable mới nhất)
# Dependency vendored → build hermetic.
# ============================================================

# ---------- Stage 1: Build ----------
FROM golang:1.26.4-alpine AS build

WORKDIR /src

COPY . .

RUN CGO_ENABLED=0 go build -mod=vendor -trimpath -ldflags="-s -w" \
    -o /out/server ./cmd/server

# ---------- Stage 2: Runtime ----------
FROM alpine:3.24.1

RUN adduser -D -H app
USER app

WORKDIR /app

COPY --from=build /out/server /usr/local/bin/server
COPY --from=build /src/client ./client

ENV PORT=8080
EXPOSE 8080

ENTRYPOINT ["server"]
