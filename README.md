# নতুন চিত্র (Notun Chitro)

Bangla news site for notunchitro.com: public site, newsroom CMS and API.

| Part | Folder | Tech | Port |
| --- | --- | --- | --- |
| Public site | `apps/web` | Next.js | 3000 |
| CMS (admin) | `apps/admin` | Next.js | 3001 |
| API and background worker | `apps/api` | Go | 8080 (local only) |
| Data | Docker volumes | PostgreSQL, Redis, NATS, SeaweedFS (media), imgproxy | internal |

## Run it on your PC (Docker Desktop)

1. Install and start **Docker Desktop**.
2. Open a terminal in this folder (in File Explorer: Shift + right click, "Open in Terminal").
3. Copy the settings file: `copy .env.example .env` (Mac/Linux: `cp .env.example .env`).
4. Start everything: `docker compose up -d --build`. The first run takes a few minutes.
5. Open:
   - Site: http://localhost:3000 (if port 3000, 3001 or 8080 is already used on your PC, change `WEB_PORT`, `ADMIN_PORT` or `API_PORT` in `.env`)
   - CMS: http://localhost:3001

First CMS login: `admin@notunchitro.com` / `ChangeMe!2026` (from `.env`). The CMS then asks you to set up
two-step verification with Google Authenticator or Authy. Change the password in **আমার অ্যাকাউন্ট**.

Useful commands:

```
docker compose ps            # what is running
docker compose logs -f api   # live logs of one service
docker compose down          # stop (data is kept)
docker compose down -v       # stop and delete all data
```

The site starts with sample stories (`SEED_DEMO=true`). Set it to `false` in `.env` before the first start of a real site.

## Everything is configured in the CMS

Nothing editorial is hard-coded. `.env` only holds infrastructure secrets (database password, encryption key).

- **সেটিংস**: site name, logo, colours, SEO, analytics, ads, OpenAI key and spend cap, Cloudflare, social login,
  push, email, widgets (prayer city, weather cities, currencies), feature switches, cache times, security.
  Secret keys are encrypted in the database with `APP_MASTER_KEY` and are only ever shown masked.
- **বিভাগ**: categories and sub-categories.
- **মেনু ও মেগা মেনু**: header menu, "more" mega menu, top bar, footer columns, mobile tab bar.
- **প্রচ্ছদ সাজান**: the six lead stories and every homepage block (order, category, layout, on/off).
- **বিজ্ঞাপন**, **উইজেট ডেটা**, **অনলাইন ভোট**, **স্থির পাতা**, **ট্যাগ, বিষয় ও ঘটনা**, **ব্যবহারকারী**, **ভূমিকা ও অনুমতি**.

## How caching works

1. Cloudflare (edge) in production.
2. Next.js data cache: every API response is tagged (`content`, `home`, `article:ID`, `section:slug`…).
3. Redis in the API, with a version key that is bumped on every change.
4. PostgreSQL.

When an editor publishes or changes a setting, the API writes an event to an outbox table, the worker picks it up
from NATS, bumps the Redis version, tells the site to revalidate the affected tags and (if Cloudflare is configured
in Settings) purges the changed URLs. A change is normally visible within a few seconds.

Pages are rendered on request (not baked into the image), so in production put a Cloudflare cache rule in front of
HTML with a short edge TTL; the worker purges it on publish.

## Development without Docker for the apps

```
docker compose up -d postgres redis nats storage imgproxy
cd apps/api   && go run ./cmd/api        # and: go run ./cmd/worker
cd apps/web   && npm install && npm run dev
cd apps/admin && npm install && npm run dev
```

The API reads `DATABASE_URL`, `REDIS_URL`, `NATS_URL`, `S3_*`, `APP_MASTER_KEY` (see `docker-compose.yml`).
Database migrations and first-time data run automatically when the API starts.

## Going to a server later

Change every value in `.env`, set `COOKIE_SECURE=true` and `SEED_DEMO=false`, put the site behind HTTPS
(Cloudflare or a reverse proxy; see `infra/`), and set the real site URL in CMS → সেটিংস → সাধারণ.
Keep `APP_MASTER_KEY` safe: without it the stored API keys cannot be read.
