#!/usr/bin/env bash
# Build frontend + server into bin/youbejam (single binary).
set -euo pipefail
cd "$(dirname "$0")"
(cd web && npm install --no-audit --no-fund && npm run build)
(cd server && go build -o ../bin/youbejam ./cmd/youbejam)
echo "OK -> bin/youbejam"
