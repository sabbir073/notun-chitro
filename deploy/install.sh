#!/usr/bin/env bash
# First install on a fresh Ubuntu/Debian VPS. Run from the project folder:
#   sudo bash deploy/install.sh             asks for the site and CMS domains
#   sudo bash deploy/install.sh --preview   no DNS needed: test addresses made from the server's IP
#                                           (https://site.1-2-3-4.sslip.io), real HTTPS
# SITE_DOMAIN, CMS_DOMAIN and ADMIN_EMAIL can also be given as environment variables.
# Safe to run again: an existing .env is never overwritten.
set -euo pipefail
cd "$(dirname "$0")/.."

if ! docker compose version >/dev/null 2>&1; then
  echo "Installing Docker…"
  curl -fsSL https://get.docker.com | sh
fi

if [ ! -f .env ]; then
  if [ "${1:-}" = --preview ]; then
    IP=${SERVER_IP:-$(curl -4fsS https://api.ipify.org)}
    SITE_DOMAIN=site.${IP//./-}.sslip.io; CMS_DOMAIN=cms.${IP//./-}.sslip.io
    ADMIN_EMAIL=${ADMIN_EMAIL:-admin@ajkeralokitosokal.com}
  fi
  ask() { [ -n "${!1:-}" ] || read -rp "$2 [$3]: " "$1" </dev/tty; [ -n "${!1:-}" ] || printf -v "$1" %s "$3"; }
  ask SITE_DOMAIN "Site domain" ajkeralokitosokal.com
  ask CMS_DOMAIN "CMS domain" "cms.$SITE_DOMAIN"
  ask ADMIN_EMAIL "First admin email" "admin@$SITE_DOMAIN"
  rnd() { openssl rand -hex "$1"; }
  ADMIN_PASSWORD="$(rnd 9)"
  umask 077
  cat > .env <<EOF
COMPOSE_FILE=docker-compose.yml:docker-compose.prod.yml
SITE_DOMAIN=$SITE_DOMAIN
CMS_DOMAIN=$CMS_DOMAIN
APP_ENV=production
POSTGRES_USER=alokitosokal
POSTGRES_PASSWORD=$(rnd 20)
POSTGRES_DB=alokitosokal
S3_ACCESS_KEY=alokitosokal
S3_SECRET_KEY=$(rnd 24)
# Encrypts the API keys saved in the CMS. Keep a copy somewhere safe.
APP_MASTER_KEY=$(rnd 32)
REVALIDATE_SECRET=$(rnd 24)
ADMIN_EMAIL=$ADMIN_EMAIL
ADMIN_PASSWORD=$ADMIN_PASSWORD
SEED_DEMO=false
COOKIE_SECURE=true
EOF
fi

docker compose up -d --build --wait --wait-timeout 600 || { docker compose ps; echo "Something did not start. See: docker compose logs"; exit 1; }

# Nightly backup at 03:30
CRON="30 3 * * * root cd $(pwd) && bash deploy/backup.sh >> /var/log/alokitosokal-backup.log 2>&1"
echo "$CRON" > /etc/cron.d/alokitosokal-backup

env_get() { grep "^$1=" .env | cut -d= -f2-; }
echo
echo "Site: https://$(env_get SITE_DOMAIN)"
echo "CMS:  https://$(env_get CMS_DOMAIN)"
echo "First login: $(env_get ADMIN_EMAIL) / $(env_get ADMIN_PASSWORD)  (change it after logging in)"
echo "Copy .env and the backups folder to a safe place outside this server."
