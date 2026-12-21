#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
(cd frontend && npm ci && npm run build)
mkdir -p bin
mkdir -p backend/dist/assets
# 古いハッシュの配信物を埋め込まない
find backend/dist/assets -maxdepth 1 -type f -name "index-*" -delete
cp -R frontend/dist/. backend/dist/
(cd backend && go vet ./... && go build -o ../bin/planner .)
