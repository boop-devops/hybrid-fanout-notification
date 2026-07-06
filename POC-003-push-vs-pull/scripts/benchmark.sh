#!/usr/bin/env bash
# Benchmark push vs pull (Task 7.3) — in-process, không cần Docker.
# Cùng N follower, ép hai route bằng threshold; kết quả điền vào
# 10-poc-validation, mục 4 (bảng 4.1/4.2/4.3).
#
# Chạy: ./scripts/benchmark.sh
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

echo "→ Benchmark push vs pull (10 / 1.000 / 100.000 followers; có thể mất ~1-2 phút)..."
go test -tags bench -count=1 -v -run TestPushVsPullBenchmark -timeout 20m ./tests/

echo "✓ Xong — chép bảng số vào docs/10-poc-validation.md (mục 4)."
