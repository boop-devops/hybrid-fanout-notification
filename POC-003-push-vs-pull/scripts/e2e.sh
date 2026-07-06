#!/usr/bin/env bash
# E2E test cho POC-003 (Task 7.4 trong 09-implementation-plan).
#
# Mặc định test server tại http://localhost:8080 (khởi động bằng
# `docker compose up -d --build` hoặc `go run ./cmd/server`).
#
# Chạy đủ CẢ HAI strategy đường push:
#   FANOUT_STRATEGY=queued docker compose up -d --build && ./scripts/e2e.sh
#   FANOUT_STRATEGY=direct docker compose up -d --build && ./scripts/e2e.sh
#
# Kịch bản tự đọc FANOUT_THRESHOLD từ /stats — không cần khớp env.
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

echo "→ Chờ server sẵn sàng tại ${BASE_URL}/health ..."
for i in $(seq 1 30); do
  if curl -fsS --max-time 2 "${BASE_URL}/health" >/dev/null 2>&1; then
    break
  fi
  if [ "$i" -eq 30 ]; then
    echo "✗ Server không sẵn sàng sau 30s" >&2
    exit 1
  fi
  sleep 1
done
echo "→ Server healthy. Cấu hình hiện tại: $(curl -fsS "${BASE_URL}/stats" | grep -oE '"(strategy|threshold)":("[^"]*"|[0-9]+)' | tr '\n' ' ' || true)"

echo "→ Chạy kịch bản E2E (TC-001 → TC-016, hybrid) ..."
cd "$ROOT"
E2E_BASE_URL="$BASE_URL" go test -tags e2e -count=1 -v -run TestHybridScenario_E2E ./tests/

echo "✓ E2E PASS"
