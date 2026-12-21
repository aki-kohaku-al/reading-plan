#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p bin backend/dist
test -f backend/dist/index.html || echo placeholder > backend/dist/index.html
d=$(mktemp -d "$PWD/bin/rptest.XXXXXXXX")
export PGHOST="$d" PGUSER="$(id -un)" PGDATABASE=rp_test
unset PGSERVICE PGPASSWORD PGPORT PGHOSTADDR PGOPTIONS
export PGSSLMODE=disable
cleanup(){
 if [[ -f "$d/db/postmaster.pid" ]]; then
  pg_ctl -D "$d/db" -w stop || return 1
 fi
 if [[ "$d" == "$PWD"/bin/rptest.???????? ]]; then rm -rf -- "$d"; fi
}
trap cleanup EXIT
initdb -D "$d/db" -A trust --locale=C.UTF-8 > "$d/init"
start_db(){ pg_ctl -D "$d/db" -l "$d/log" -o "-h '' -k '$d'" -w start; }
stop_db(){ pg_ctl -D "$d/db" -w stop; }
start_db
createdb rp_test
(cd backend && RP_TEMP=1 go test -count=1 -v ./...)
counts(){ psql -XAt -v ON_ERROR_STOP=1 "$1" -c 'SELECT (SELECT count(*) FROM books), (SELECT count(*) FROM favorites)'; }
expected=$(counts rp_test)
stop_db
start_db
pg_dump -Fc > "$d/test.dump"
pg_restore --list "$d/test.dump" >/dev/null
createdb recovered
pg_restore --no-owner --no-privileges --exit-on-error -d recovered < "$d/test.dump"
for db in rp_test recovered; do
 [[ $(counts "$db") == "$expected" ]]
 psql -X -v ON_ERROR_STOP=1 "$db" < scripts/check.sql
done
