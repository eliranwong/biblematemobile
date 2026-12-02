#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BASE_DIR="${1:-$HOME/biblemate}"

echo "Starting BibleMate Go mobile server (base-dir: $BASE_DIR) on http://127.0.0.1:33356 ..."
(cd "$ROOT/go" && go run ./cmd/server --base-dir "$BASE_DIR" --addr "127.0.0.1:33356") &
GO_PID=$!
trap 'kill $GO_PID 2>/dev/null || true' EXIT

echo ""
echo ">>> Open the Mobile UI in your browser at: http://localhost:5173"
echo ">>> (Go API & Media backend is running at http://127.0.0.1:33356)"
echo ""

cd "$ROOT/frontend"
npm run dev
