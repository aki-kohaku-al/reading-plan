#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
[[ $# == 1 && $1 =~ ^https?://[a-zA-Z0-9][a-zA-Z0-9.-]*(:[0-9]{1,5})?$ ]] || { echo '末尾の / を除いたOriginを指定してください' >&2; exit 1; }
[[ ! -e .env && ! -L .env ]] || { echo '.env は既にあります' >&2; exit 1; }
password=$(od -An -N32 -tx1 /dev/urandom | tr -d ' \n')
[[ ${#password} == 64 ]]
set -C
{
 printf '%s\n' COMPOSE_PROJECT_NAME=reading_plan POSTGRES_DB=reading_plan POSTGRES_USER=reader
 printf 'POSTGRES_PASSWORD=%s\nAPP_ORIGIN=%s\n' "$password" "$1"
} > .env
