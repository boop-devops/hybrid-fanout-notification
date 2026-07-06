#!/usr/bin/env bash
# E2E test cho POC-001 (Task 6.4 + 7.3 trong 09-implementation-plan).
#
# Mặc định test server tại http://localhost:8080 (khởi động bằng
# `docker compose up -d --build` hoặc `go run ./cmd/server`).
#
# Dùng:   ./scripts/e2e.sh
#         BASE_URL=http://localhost:9090 ./scripts/e2e.sh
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
echo "→ Server healthy."

echo "→ Chạy kịch bản E2E (TC-001 → TC-006) ..."
cd "$ROOT"
E2E_BASE_URL="$BASE_URL" go test -tags e2e -count=1 -v -run TestPushScenario_E2E ./tests/

echo "✓ E2E PASS"
