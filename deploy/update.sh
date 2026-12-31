#!/usr/bin/env bash
# Pull the latest code and restart. Data and settings are kept.
set -euo pipefail
cd "$(dirname "$0")/.."
bash deploy/backup.sh
git pull --ff-only
docker compose up -d --build --wait --wait-timeout 600
docker compose up -d --force-recreate --no-deps caddy # reads deploy/Caddyfile again
docker image prune -f >/dev/null
docker compose ps
