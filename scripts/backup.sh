#!/usr/bin/env bash
set -euo pipefail
umask 077
dest=$(realpath -e -- "${1:?保存先ディレクトリを指定してください}")
cd "$(dirname "$0")/.."
[[ -d "$dest" && "$dest/" != "$(pwd -P)/"* ]] || { echo 'プロジェクト外に保存してください' >&2; exit 1; }
tmp=$(mktemp "$dest/.partial.XXXXXXXX")
trap 'rm -f -- "$tmp"' EXIT
file="$dest/reading-$(date -u +%Y%m%dT%H%M%SZ)-${tmp##*.}.dump"
docker compose exec -T db sh -ec 'exec pg_dump -Fc -U "$POSTGRES_USER" "$POSTGRES_DB"' > "$tmp"
docker compose exec -T db pg_restore --list < "$tmp" >/dev/null
ln -- "$tmp" "$file"
echo "$file"
