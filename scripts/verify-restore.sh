#!/usr/bin/env bash
set -euo pipefail
dump=$(realpath -e -- "${1:?ダンプを指定してください}")
[[ -f "$dump" && -s "$dump" ]]
cd "$(dirname "$0")/.."
# 新規コンテナは外部接続なし。終了時に匿名ボリュームも破棄する。
id=$(docker run -d --rm --network none -e POSTGRES_HOST_AUTH_METHOD=trust postgres:17)
trap 'docker stop "$id" >/dev/null' EXIT
for i in {1..90}; do
 if docker exec "$id" pg_isready -h 127.0.0.1 -U postgres >/dev/null; then break; fi
 sleep 1
done
docker exec "$id" createdb -h 127.0.0.1 -U postgres recovered
docker exec -i "$id" pg_restore -U postgres -d recovered --no-owner --no-privileges --exit-on-error < "$dump"
docker exec -i "$id" psql -X -U postgres -d recovered -v ON_ERROR_STOP=1 < scripts/check.sql
