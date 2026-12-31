#!/usr/bin/env bash
# Restore a backup: bash deploy/restore.sh 20270101-033000
# This REPLACES the current database, and the photos when that backup still has its photo archive.
# Only the 2 newest photo archives are kept; for older backups the photos now on the server stay.
set -euo pipefail
cd "$(dirname "$0")/.."
T=${1:?usage: deploy/restore.sh <time from the backup file name>}
test -f "backups/db-$T.dump" || { echo "backups/db-$T.dump not found" >&2; exit 1; }
MEDIA="backups/media-$T.tar.gz"
if [ -f "$MEDIA" ]; then WHAT="ALL current data"; else WHAT="the database (this backup has no photo archive, current photos stay)"; fi
read -rp "Replace $WHAT with backup $T? Type yes: " A; [ "$A" = yes ]
docker compose stop api worker web admin
docker compose exec -T postgres sh -c 'pg_restore --clean --if-exists --no-owner -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < "backups/db-$T.dump"
if [ -f "$MEDIA" ]; then
  docker compose stop storage
  docker compose run --rm -T --no-deps --entrypoint sh storage -c 'find /data -mindepth 1 -delete; tar -C /data -xzf -' < "$MEDIA"
fi
docker compose up -d --wait
docker compose exec -T redis redis-cli FLUSHALL
docker compose restart web
