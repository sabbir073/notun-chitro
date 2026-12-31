#!/usr/bin/env bash
# Restore a backup: bash deploy/restore.sh 20270101-033000
# This REPLACES the current database and media.
set -euo pipefail
cd "$(dirname "$0")/.."
T=${1:?usage: deploy/restore.sh <time from the backup file name>}
test -f "backups/db-$T.dump" && test -f "backups/media-$T.tar.gz"
read -rp "Replace ALL current data with backup $T? Type yes: " A; [ "$A" = yes ]
docker compose stop api worker web admin
docker compose exec -T postgres sh -c 'pg_restore --clean --if-exists --no-owner -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < "backups/db-$T.dump"
docker compose stop storage
docker compose run --rm -T --no-deps --entrypoint sh storage -c 'find /data -mindepth 1 -delete; tar -C /data -xzf -' < "backups/media-$T.tar.gz"
docker compose up -d --wait
docker compose exec -T redis redis-cli FLUSHALL
docker compose restart web
