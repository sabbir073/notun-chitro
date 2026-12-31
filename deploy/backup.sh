#!/usr/bin/env bash
# Backup into ./backups: database dumps for 14 days, the 2 newest photo archives.
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
mkdir -p backups
trap 'rm -f backups/*.part' EXIT
T=$(date +%Y%m%d-%H%M%S)
docker compose exec -T postgres sh -c 'pg_dump -Fc -U "$POSTGRES_USER" "$POSTGRES_DB"' > "backups/db-$T.dump.part"
mv "backups/db-$T.dump.part" "backups/db-$T.dump"
find backups -type f -name 'db-*.dump' -mtime +14 -delete

# Photos hardly compress, so an archive needs about as much space as the photos. Leave 2 GB for the site itself.
NEED=$(($(docker compose exec -T storage du -sk /data | cut -f1) + 2 * 1024 * 1024))
FREE=$(df -Pk backups | awk 'NR==2 {print $4}')
if [ "$FREE" -lt "$NEED" ]; then
  echo "ERROR: photos NOT backed up: $((FREE / 1024)) MB free, $((NEED / 1024)) MB needed. The database dump db-$T.dump is saved. Free some disk space and run deploy/backup.sh again." >&2
  exit 1
fi
docker compose exec -T storage tar -C /data -czf - . > "backups/media-$T.tar.gz.part" || [ $? -eq 1 ] # 1 = a file changed while reading
mv "backups/media-$T.tar.gz.part" "backups/media-$T.tar.gz"
ls -1 backups/media-*.tar.gz | sort -r | tail -n +3 | xargs -r rm -f
ls -lh "backups/db-$T.dump" "backups/media-$T.tar.gz"
