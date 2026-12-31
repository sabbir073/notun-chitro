#!/usr/bin/env bash
# Database + media backup into ./backups, keeping the last 14 days.
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
mkdir -p backups
T=$(date +%Y%m%d-%H%M%S)
docker compose exec -T postgres sh -c 'pg_dump -Fc -U "$POSTGRES_USER" "$POSTGRES_DB"' > "backups/db-$T.dump.part"
mv "backups/db-$T.dump.part" "backups/db-$T.dump"
docker compose exec -T storage tar -C /data -czf - . > "backups/media-$T.tar.gz.part" || [ $? -eq 1 ] # 1 = a file changed while reading
mv "backups/media-$T.tar.gz.part" "backups/media-$T.tar.gz"
find backups -type f -mtime +14 -delete
ls -lh backups | tail -2
