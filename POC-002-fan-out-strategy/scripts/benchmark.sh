#!/usr/bin/env bash
# Benchmark direct vs queued (Task 7.3) — in-process, không cần Docker.
# Kết quả điền vào 10-poc-validation, mục 4.
#
# Chạy: ./scripts/benchmark.sh
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

echo "→ Benchmark fan-out (10 / 1.000 / 100.000 followers; có thể mất ~1-2 phút)..."
go test -tags bench -count=1 -v -run TestFanoutBenchmark -timeout 20m ./tests/

echo "✓ Xong — chép bảng số vào docs/10-poc-validation.md (mục 4)."
