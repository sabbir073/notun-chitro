# আজকের আলোকিত সকাল (The Daily Ajker Alokito Sokal)

Bangla news site for ajkeralokitosokal.com: public site, newsroom CMS and API.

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

First CMS login: `admin@ajkeralokitosokal.com` / `ChangeMe!2026` (from `.env`). The CMS then asks you to set up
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

Pages are rendered on request (not baked into the image) and are the same for every visitor; anything personal
(login state, saved stories, "my district") loads in the browser afterwards. Every page is sent with
`Cache-Control: public, s-maxage=60, stale-while-revalidate=600`, so in production add a Cloudflare cache rule
("eligible for cache", respect origin TTL) for HTML. The worker purges changed URLs on publish.

This matters for traffic: measured on a 4-core machine, one `web` container renders roughly 40 to 85 pages a second
on its own, while the API answers about 4,000 requests a second. With the edge cache in front, the origin only
renders each page about once a minute.

## Readers, push, analytics and AI

- **Reader accounts** (`/login`, `/account`): email and password, optional Google sign-in (client ID in
  সেটিংস → সোশ্যাল লগইন), password reset by email (needs SMTP in সেটিংস → ইমেইল). Saved stories (`/saved`) also work
  offline; `/for-you` ranks stories by chosen topics, district and reading history.
- **Web push**: create VAPID keys and switch it on in সেটিংস → ওয়েব পুশ. Send from CMS → পুশ নোটিফিকেশন, or tick
  "send push" when publishing a story or a breaking item.
- **Analytics** (CMS → অ্যানালিটিক্স): first-party page views, sources, devices, top stories and reporter statistics.
  No personal data is stored. GA4 can be added beside it in settings.
- **AI** (সেটিংস → এআই): works with an OpenAI key (or any compatible API address). Editor helpers (headlines,
  summary, SEO, tags, proofreading, context box), daily brief draft, "ask this story", listen (text to speech, made
  once per story) and comment spam scoring. Each can be switched off, and a monthly spend cap stops all of them.
- **Avro phonetic typing** in the whole CMS: the "A English / অ অভ্র" button in the header, or Ctrl+M.

## CMS language and site fonts

- The CMS opens in **English** and every person can switch to **বাংলা** with the button in the header (also on the
  login screen); the choice is remembered in their browser. The public site is always Bangla.
  The CMS code carries Bangla text; English lives in one file, `apps/admin/lib/i18n-en.ts`, keyed by the Bangla
  text. Text inside JSX is translated automatically (`apps/admin/lib/jsx/`); add a line to that file for new text.
- Site fonts are chosen in সেটিংস → ডিজাইন ও রং (Settings → Design & colours): Noto Serif Bengali (default), Hind Siliguri, Anek Bangla,
  Noto Sans Bengali, or a custom font by giving the address of a licensed `.woff2` file.

## Security notes

- Staff login: per-account lockout, per-address rate limit and optional 2FA. Reader login and sign-up are rate limited.
- Every state-changing request needs the `X-Requested-With` header (CSRF) and a same-site cookie.
- Secret settings are encrypted at rest and only shown masked. Push subscriptions are accepted only for the
  browser vendors' push services.
- The API trusts `CF-Connecting-IP` / `X-Forwarded-For` for rate limits, so on a server only Cloudflare (or your
  reverse proxy) should be able to reach the origin.

## Development without Docker for the apps

```
docker compose up -d postgres redis nats storage imgproxy
cd apps/api   && go run ./cmd/api        # and: go run ./cmd/worker
cd apps/web   && npm install && npm run dev
cd apps/admin && npm install && npm run dev
```

The API reads `DATABASE_URL`, `REDIS_URL`, `NATS_URL`, `S3_*`, `APP_MASTER_KEY` (see `docker-compose.yml`).
Database migrations and first-time data run automatically when the API starts.

## Installing on a VPS

You need a VPS with Ubuntu 22.04 or newer (4 CPU cores, 8 GB RAM and 80 GB disk is a comfortable start) and access to
the domain's DNS.

1. **Test first, without touching DNS**: `ajkeralokitosokal.com` still serves the live WordPress site, so install with
   `sudo bash deploy/install.sh --preview`. The site and CMS open with HTTPS on `site.<ip>.sslip.io` and `cms.<ip>.sslip.io`
   (sslip.io is a free public DNS service that turns such names into the server's IP). While testing, set
   CMS → Settings → Site URL to the test address so links in emails and notifications work.
   **Going live**: point `ajkeralokitosokal.com`, `www` and `cms` (A records) to the VPS, change `SITE_DOMAIN` and `CMS_DOMAIN`
   in `.env`, run `docker compose up -d`, and set the Site URL back. Data is kept. Add an `www` record or remove the
   `www.` block from `deploy/Caddyfile`.
2. **Firewall**: allow only SSH, 80 and 443: `ufw allow OpenSSH && ufw allow 80 && ufw allow 443 && ufw enable`.
3. **Install**: copy or clone this repository to the server, then run `sudo bash deploy/install.sh` (add `--preview` for a test address). It installs Docker,
   creates strong passwords in `.env`, builds and starts everything with HTTPS, adds a nightly backup and prints the
   first CMS login.
4. **First login**: open the CMS address, set up two-step verification and change the password.
5. **Settings to fill in** (CMS → Settings): site URL (if not `https://ajkeralokitosokal.com`), SMTP, analytics ID, Cloudflare, OpenAI,
   push keys. Write the privacy, terms and corrections pages in CMS → Pages.
6. **Cloudflare** (recommended): turn the proxy on for the site after the HTTPS certificate exists, SSL mode
   **Full (strict)**, and add the HTML cache rule described above.

| Task | Command |
| --- | --- |
| Update to the latest code | `sudo bash deploy/update.sh` |
| Back up now | `sudo bash deploy/backup.sh` (files in `backups/`: database kept 14 days, photos the 2 newest archives) |
| Restore | `sudo bash deploy/restore.sh 20270101-033000` |
| Logs | `docker compose logs -f api` |

Keep a copy of `.env` and the backups outside the server. Without `APP_MASTER_KEY` the stored API keys cannot be read.

### Moving the old WordPress articles

Both ways below copy every published story with its photos, date and categories. They can be stopped and run again at any
time: finished stories are skipped, stories changed in WordPress are refreshed, stories edited in the CMS are left alone, and
missing photos are tried again. Nothing on the old site is changed. Run once more just before moving the DNS to pick up new stories.

**With the WordPress plugin** (the old host's bot check stops reading from outside, so use this one):

1. On the VPS: `docker compose exec api /app/import-wp -key` prints a key that works for 14 days.
2. In the old WordPress: Plugins → Add New → Upload Plugin, choose the zip of `deploy/wordpress-plugin/alokito-sokal-mover`, activate.
3. Tools → Move to new site: enter the new site's address and the key, try the newest 100, then move everything.
   Keep the page open while it runs.
4. Afterwards delete the plugin and run `docker compose exec api /app/import-wp -revoke`.

**Reading the old site from the VPS**, only if its host allows the VPS's IP address: `docker compose exec api /app/import-wp`
(`-limit 100` for a trial, `-ip <old server IP>` after the DNS has moved).

- Expect roughly 5 GB of photos.
- Old article (`/old-title/`, `/?p=123`) and category (`/category/…`) addresses redirect to the new ones.

## Brand

Default logo files are in `apps/web/public` (`logo.png`, `logo-dark.png`, `icon-*.png`, `favicon.png`, `og-default.png`),
cleaned up from the newspaper's own logo. Logo, dark logo, favicon, share image and the three theme colours can all be
replaced in CMS → Settings without a new build.
