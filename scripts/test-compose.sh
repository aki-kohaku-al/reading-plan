#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
d=$(mktemp -d /tmp/rpcheck.XXXXXXXX)
cleanup_files(){ rm -f "$d/compose.yaml" "$d"/*.dump; rmdir "$d"; }
trap cleanup_files EXIT
project="rptest$(od -An -N8 -tx1 /dev/urandom | tr -d ' \n')"
export COMPOSE_PROJECT_NAME="$project" POSTGRES_DB=rp_test POSTGRES_USER=rp_test
POSTGRES_PASSWORD=$(od -An -N32 -tx1 /dev/urandom | tr -d ' \n')
export POSTGRES_PASSWORD
port=$(python3 -c 'import socket
with socket.socket() as s:
 s.bind(("127.0.0.1",0))
 print(s.getsockname()[1])')
[[ $port != 18080 ]]
export APP_ORIGIN="http://127.0.0.1:$port"
sed "s/127.0.0.1:18080:8080/127.0.0.1:$port:8080/" compose.yaml > "$d/compose.yaml"
# 同じプロジェクト名をバックアップにも渡す
export COMPOSE_FILE="$d/compose.yaml" COMPOSE_DISABLE_ENV_FILE=1
compose(){ docker compose -p "$project" -f "$COMPOSE_FILE" --project-directory "$PWD" --env-file /dev/null "$@"; }
compose config --quiet
docker info --format '{{.ServerVersion}}'
cleanup(){
 compose down --volumes
 cleanup_files
}
trap cleanup EXIT
compose up -d --build --wait
compose ps
app_ports=$(docker port "$(compose ps -q app)")
db_ports=$(docker port "$(compose ps -q db)")
[[ $app_ports == "8080/tcp -> 127.0.0.1:$port" && -z $db_ports ]] || {
 echo 'appの公開先またはDBの非公開設定が想定と異なります' >&2
 exit 1
}
curl -fsS "$APP_ORIGIN/api/health"
post(){
 curl -fsS -H "Origin: $APP_ORIGIN" -H 'X-Reading-Plan: 1' -H 'Content-Type: application/json' -d "$2" "$APP_ORIGIN/api/$1" >/dev/null
}
post books '{"title":"試験本"}'
post books/1/favorites '{"page_no":7,"scene":"復元確認"}'
check_records(){
 curl -fsS "$APP_ORIGIN/api/books/1" | python3 -c '
import json, sys
b = json.load(sys.stdin)
if b["title"] != "試験本" or b["favorite_count"] != 1:
    sys.exit("試験本またはお気に入り件数が一致しません")'
}
check_records
compose restart
compose up -d --wait
check_records
bash scripts/backup.sh "$d"
restored=$(bash scripts/verify-restore.sh "$d"/*.dump)
echo "$restored"
grep -Eq '^[[:space:]]*1[[:space:]]*\|[[:space:]]*1[[:space:]]*$' <<< "$restored" || {
 echo '復元後の件数が本1冊・お気に入り1件と一致しません' >&2
 exit 1
}
