-- আজকের আলোকিত সকাল — initial schema
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS unaccent;

-- ───────── Settings (everything configurable lives here) ─────────
CREATE TABLE settings (
  key         TEXT PRIMARY KEY,
  value       JSONB NOT NULL DEFAULT '{}'::jsonb,
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_by  BIGINT
);

-- ───────── Staff, roles, sessions ─────────
CREATE TABLE roles (
  id          SERIAL PRIMARY KEY,
  key         TEXT UNIQUE NOT NULL,
  name        TEXT NOT NULL,
  permissions TEXT[] NOT NULL DEFAULT '{}',
  require_2fa BOOLEAN NOT NULL DEFAULT false,
  is_system   BOOLEAN NOT NULL DEFAULT false,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE staff_users (
  id              BIGSERIAL PRIMARY KEY,
  email           TEXT UNIQUE NOT NULL,
  name            TEXT NOT NULL,
  password_hash   TEXT NOT NULL,
  role_id         INT NOT NULL REFERENCES roles(id),
  district_id     INT,
  avatar_media_id BIGINT,
  totp_secret     TEXT,
  totp_enabled    BOOLEAN NOT NULL DEFAULT false,
  is_active       BOOLEAN NOT NULL DEFAULT true,
  failed_logins   INT NOT NULL DEFAULT 0,
  locked_until    TIMESTAMPTZ,
  last_login_at   TIMESTAMPTZ,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE staff_sessions (
  id          BIGSERIAL PRIMARY KEY,
  token_hash  TEXT UNIQUE NOT NULL,
  user_id     BIGINT NOT NULL REFERENCES staff_users(id) ON DELETE CASCADE,
  mfa_passed  BOOLEAN NOT NULL DEFAULT false,
  ip          TEXT,
  user_agent  TEXT,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at  TIMESTAMPTZ NOT NULL
);
CREATE INDEX ON staff_sessions(user_id);

CREATE TABLE audit_logs (
  id          BIGSERIAL PRIMARY KEY,
  user_id     BIGINT,
  action      TEXT NOT NULL,
  entity      TEXT,
  entity_id   TEXT,
  data        JSONB,
  ip          TEXT,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ON audit_logs(created_at DESC);
CREATE INDEX ON audit_logs(entity, entity_id);

-- ───────── Taxonomy ─────────
CREATE TABLE sections (
  id           SERIAL PRIMARY KEY,
  parent_id    INT REFERENCES sections(id) ON DELETE SET NULL,
  slug         TEXT UNIQUE NOT NULL,
  name         TEXT NOT NULL,
  description  TEXT NOT NULL DEFAULT '',
  seo_title    TEXT NOT NULL DEFAULT '',
  seo_desc     TEXT NOT NULL DEFAULT '',
  color        TEXT NOT NULL DEFAULT '',
  sort         INT NOT NULL DEFAULT 0,
  is_active    BOOLEAN NOT NULL DEFAULT true,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE menus (
  id     SERIAL PRIMARY KEY,
  key    TEXT UNIQUE NOT NULL,       -- main, more (mega menu), top, footer_sections, footer_more, footer_services, footer_bottom, mobile_tabs
  name   TEXT NOT NULL
);
CREATE TABLE menu_items (
  id          SERIAL PRIMARY KEY,
  menu_id     INT NOT NULL REFERENCES menus(id) ON DELETE CASCADE,
  parent_id   INT REFERENCES menu_items(id) ON DELETE CASCADE,
  label       TEXT NOT NULL,
  url         TEXT NOT NULL DEFAULT '',
  section_id  INT REFERENCES sections(id) ON DELETE SET NULL,
  icon        TEXT NOT NULL DEFAULT '',
  highlight   BOOLEAN NOT NULL DEFAULT false,
  new_tab     BOOLEAN NOT NULL DEFAULT false,
  sort        INT NOT NULL DEFAULT 0,
  is_active   BOOLEAN NOT NULL DEFAULT true
);
CREATE INDEX ON menu_items(menu_id, sort);

CREATE TABLE tags (
  id          SERIAL PRIMARY KEY,
  slug        TEXT UNIQUE NOT NULL,
  name        TEXT NOT NULL,
  kind        TEXT NOT NULL DEFAULT 'tag',   -- tag | topic | event (ঘটনাপ্রবাহ)
  intro       TEXT NOT NULL DEFAULT '',
  cover_media_id BIGINT,
  is_trending BOOLEAN NOT NULL DEFAULT false,
  trending_sort INT NOT NULL DEFAULT 0,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX tags_name_trgm ON tags USING gin (name gin_trgm_ops);

-- ───────── Locations ─────────
CREATE TABLE divisions (id INT PRIMARY KEY, name TEXT NOT NULL, name_bn TEXT NOT NULL, slug TEXT UNIQUE NOT NULL);
CREATE TABLE districts (id INT PRIMARY KEY, division_id INT NOT NULL REFERENCES divisions(id), name TEXT NOT NULL, name_bn TEXT NOT NULL, slug TEXT UNIQUE NOT NULL);
CREATE TABLE upazilas  (id INT PRIMARY KEY, district_id INT NOT NULL REFERENCES districts(id), name TEXT NOT NULL, name_bn TEXT NOT NULL, slug TEXT NOT NULL);
CREATE INDEX ON districts(division_id);
CREATE INDEX ON upazilas(district_id);

-- ───────── Media ─────────
CREATE TABLE media (
  id          BIGSERIAL PRIMARY KEY,
  object_key  TEXT UNIQUE NOT NULL,
  kind        TEXT NOT NULL DEFAULT 'image',   -- image | audio | video | file
  mime        TEXT NOT NULL,
  size_bytes  BIGINT NOT NULL DEFAULT 0,
  width       INT NOT NULL DEFAULT 0,
  height      INT NOT NULL DEFAULT 0,
  title       TEXT NOT NULL DEFAULT '',
  caption     TEXT NOT NULL DEFAULT '',
  credit      TEXT NOT NULL DEFAULT '',
  alt         TEXT NOT NULL DEFAULT '',
  focal_x     REAL NOT NULL DEFAULT 0.5,
  focal_y     REAL NOT NULL DEFAULT 0.5,
  uploaded_by BIGINT REFERENCES staff_users(id) ON DELETE SET NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX media_search ON media USING gin ((caption || ' ' || credit || ' ' || title) gin_trgm_ops);

-- ───────── Articles ─────────
CREATE TABLE articles (
  id                 BIGSERIAL PRIMARY KEY,
  slug               TEXT NOT NULL,
  type               TEXT NOT NULL DEFAULT 'news',   -- news | opinion | live | video | photo | podcast | editorial
  status             TEXT NOT NULL DEFAULT 'draft',  -- draft | review | scheduled | published | unpublished | trashed
  kicker             TEXT NOT NULL DEFAULT '',
  headline           TEXT NOT NULL,
  subheadline        TEXT NOT NULL DEFAULT '',
  summary            TEXT NOT NULL DEFAULT '',
  body               JSONB NOT NULL DEFAULT '{"type":"doc","content":[]}'::jsonb,
  body_html          TEXT NOT NULL DEFAULT '',
  body_text          TEXT NOT NULL DEFAULT '',
  seo_title          TEXT NOT NULL DEFAULT '',
  seo_desc           TEXT NOT NULL DEFAULT '',
  social_title       TEXT NOT NULL DEFAULT '',
  byline             TEXT NOT NULL DEFAULT '',
  dateline           TEXT NOT NULL DEFAULT '',
  primary_section_id INT REFERENCES sections(id),
  featured_media_id  BIGINT REFERENCES media(id) ON DELETE SET NULL,
  video_url          TEXT NOT NULL DEFAULT '',
  audio_media_id     BIGINT REFERENCES media(id) ON DELETE SET NULL,
  is_breaking        BOOLEAN NOT NULL DEFAULT false,
  is_sponsored       BOOLEAN NOT NULL DEFAULT false,
  comments_enabled   BOOLEAN NOT NULL DEFAULT true,
  send_push          BOOLEAN NOT NULL DEFAULT false,
  report_type        TEXT NOT NULL DEFAULT '',
  transparency       JSONB NOT NULL DEFAULT '{}'::jsonb,
  reading_minutes    INT NOT NULL DEFAULT 1,
  word_count         INT NOT NULL DEFAULT 0,
  view_count         BIGINT NOT NULL DEFAULT 0,
  author_id          BIGINT REFERENCES staff_users(id) ON DELETE SET NULL,
  last_editor_id     BIGINT REFERENCES staff_users(id) ON DELETE SET NULL,
  locked_by          BIGINT REFERENCES staff_users(id) ON DELETE SET NULL,
  locked_at          TIMESTAMPTZ,
  scheduled_at       TIMESTAMPTZ,
  published_at       TIMESTAMPTZ,
  first_published_at TIMESTAMPTZ,
  created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  search_tsv         tsvector
);
CREATE INDEX articles_pub ON articles(status, published_at DESC);
CREATE INDEX articles_section ON articles(primary_section_id, published_at DESC) WHERE status = 'published';
CREATE INDEX articles_sched ON articles(scheduled_at) WHERE status = 'scheduled';
CREATE INDEX articles_head_trgm ON articles USING gin (headline gin_trgm_ops);
CREATE INDEX articles_tsv ON articles USING gin (search_tsv);
CREATE INDEX articles_views ON articles(view_count DESC) WHERE status = 'published';

CREATE TABLE article_sections (article_id BIGINT REFERENCES articles(id) ON DELETE CASCADE, section_id INT REFERENCES sections(id) ON DELETE CASCADE, PRIMARY KEY (article_id, section_id));
CREATE INDEX ON article_sections(section_id);
CREATE TABLE article_tags (article_id BIGINT REFERENCES articles(id) ON DELETE CASCADE, tag_id INT REFERENCES tags(id) ON DELETE CASCADE, PRIMARY KEY (article_id, tag_id));
CREATE INDEX ON article_tags(tag_id);
CREATE TABLE article_locations (
  article_id  BIGINT REFERENCES articles(id) ON DELETE CASCADE,
  division_id INT REFERENCES divisions(id),
  district_id INT REFERENCES districts(id),
  upazila_id  INT REFERENCES upazilas(id)
);
CREATE INDEX ON article_locations(article_id);
CREATE INDEX ON article_locations(district_id);
CREATE INDEX ON article_locations(division_id);
CREATE INDEX ON article_locations(upazila_id);
CREATE TABLE article_media (article_id BIGINT REFERENCES articles(id) ON DELETE CASCADE, media_id BIGINT REFERENCES media(id) ON DELETE CASCADE, sort INT NOT NULL DEFAULT 0, caption TEXT NOT NULL DEFAULT '', PRIMARY KEY (article_id, media_id));

CREATE TABLE article_revisions (
  id          BIGSERIAL PRIMARY KEY,
  article_id  BIGINT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
  editor_id   BIGINT REFERENCES staff_users(id) ON DELETE SET NULL,
  headline    TEXT NOT NULL,
  snapshot    JSONB NOT NULL,
  note        TEXT NOT NULL DEFAULT '',
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ON article_revisions(article_id, created_at DESC);

CREATE TABLE corrections (
  id          BIGSERIAL PRIMARY KEY,
  article_id  BIGINT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
  note        TEXT NOT NULL,
  created_by  BIGINT REFERENCES staff_users(id) ON DELETE SET NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE live_updates (
  id          BIGSERIAL PRIMARY KEY,
  article_id  BIGINT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
  title       TEXT NOT NULL DEFAULT '',
  body_html   TEXT NOT NULL,
  is_pinned   BOOLEAN NOT NULL DEFAULT false,
  is_key      BOOLEAN NOT NULL DEFAULT false,
  created_by  BIGINT REFERENCES staff_users(id) ON DELETE SET NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ON live_updates(article_id, created_at DESC);

-- ───────── Homepage manager ─────────
CREATE TABLE homepage_blocks (
  id          SERIAL PRIMARY KEY,
  type        TEXT NOT NULL,                 -- lead | brief | ad | district | section | section_row | widgets | photo_gallery | video | opinion | timeline_podcast_poll | custom_html
  title       TEXT NOT NULL DEFAULT '',
  layout      TEXT NOT NULL DEFAULT '',      -- layout variant (see web BlockRenderer)
  config      JSONB NOT NULL DEFAULT '{}'::jsonb,  -- e.g. {"sections":[1,2,3],"count":6,"source":"auto|manual","articles":[...]}
  sort        INT NOT NULL DEFAULT 0,
  is_active   BOOLEAN NOT NULL DEFAULT true,
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE homepage_slots (
  slot        TEXT PRIMARY KEY,               -- lead_1, lead_2 ... secondary_1 ...
  article_id  BIGINT REFERENCES articles(id) ON DELETE SET NULL,
  pinned      BOOLEAN NOT NULL DEFAULT false,
  updated_by  BIGINT,
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ───────── Breaking news ─────────
CREATE TABLE breaking_news (
  id          BIGSERIAL PRIMARY KEY,
  text        TEXT NOT NULL,
  url         TEXT NOT NULL DEFAULT '',
  article_id  BIGINT REFERENCES articles(id) ON DELETE SET NULL,
  show_ticker BOOLEAN NOT NULL DEFAULT true,
  show_banner BOOLEAN NOT NULL DEFAULT false,
  send_push   BOOLEAN NOT NULL DEFAULT false,
  is_active   BOOLEAN NOT NULL DEFAULT true,
  expires_at  TIMESTAMPTZ,
  created_by  BIGINT REFERENCES staff_users(id) ON DELETE SET NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ───────── Ads ─────────
CREATE TABLE ads (
  id          BIGSERIAL PRIMARY KEY,
  name        TEXT NOT NULL,
  slot        TEXT NOT NULL,          -- header_leaderboard, home_after_lead, sidebar_top, sidebar_sticky, article_inline_1, article_inline_2, mobile_sticky, section_between
  kind        TEXT NOT NULL DEFAULT 'image',   -- image | html | adsense
  media_id    BIGINT REFERENCES media(id) ON DELETE SET NULL,
  target_url  TEXT NOT NULL DEFAULT '',
  html        TEXT NOT NULL DEFAULT '',
  device      TEXT NOT NULL DEFAULT 'all',     -- all | desktop | mobile
  priority    INT NOT NULL DEFAULT 0,
  is_sponsored BOOLEAN NOT NULL DEFAULT false,
  starts_at   TIMESTAMPTZ,
  ends_at     TIMESTAMPTZ,
  is_active   BOOLEAN NOT NULL DEFAULT true,
  impressions BIGINT NOT NULL DEFAULT 0,
  clicks      BIGINT NOT NULL DEFAULT 0,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ON ads(slot, is_active);

-- ───────── Polls ─────────
CREATE TABLE polls (
  id          BIGSERIAL PRIMARY KEY,
  question    TEXT NOT NULL,
  is_active   BOOLEAN NOT NULL DEFAULT true,
  show_on_home BOOLEAN NOT NULL DEFAULT false,
  ends_at     TIMESTAMPTZ,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE poll_options (
  id       BIGSERIAL PRIMARY KEY,
  poll_id  BIGINT NOT NULL REFERENCES polls(id) ON DELETE CASCADE,
  label    TEXT NOT NULL,
  votes    BIGINT NOT NULL DEFAULT 0,
  sort     INT NOT NULL DEFAULT 0
);

-- ───────── Comments ─────────
CREATE TABLE comments (
  id          BIGSERIAL PRIMARY KEY,
  article_id  BIGINT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
  parent_id   BIGINT REFERENCES comments(id) ON DELETE CASCADE,
  reader_id   BIGINT,
  name        TEXT NOT NULL,
  body        TEXT NOT NULL,
  status      TEXT NOT NULL DEFAULT 'pending',  -- pending | approved | rejected | spam
  risk_score  REAL NOT NULL DEFAULT 0,
  ip          TEXT,
  likes       INT NOT NULL DEFAULT 0,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  moderated_by BIGINT,
  moderated_at TIMESTAMPTZ
);
CREATE INDEX ON comments(article_id, status, created_at DESC);
CREATE INDEX ON comments(status, risk_score DESC);

-- ───────── Widget data (filled by worker or entered manually in CMS) ─────────
CREATE TABLE widget_data (
  key         TEXT PRIMARY KEY,   -- prayer:dhaka, weather, gold, currency, dse, scores, horoscope
  data        JSONB NOT NULL,
  source      TEXT NOT NULL DEFAULT 'manual',
  fetched_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ───────── Static pages ─────────
CREATE TABLE pages (
  id          SERIAL PRIMARY KEY,
  slug        TEXT UNIQUE NOT NULL,
  title       TEXT NOT NULL,
  body_html   TEXT NOT NULL DEFAULT '',
  seo_desc    TEXT NOT NULL DEFAULT '',
  is_active   BOOLEAN NOT NULL DEFAULT true,
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ───────── Outbox for reliable events ─────────
CREATE TABLE outbox_events (
  id          BIGSERIAL PRIMARY KEY,
  subject     TEXT NOT NULL,
  payload     JSONB NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  sent_at     TIMESTAMPTZ,
  attempts    INT NOT NULL DEFAULT 0
);
CREATE INDEX outbox_pending ON outbox_events(id) WHERE sent_at IS NULL;

-- ───────── Daily analytics rollup ─────────
CREATE TABLE article_stats_daily (
  article_id BIGINT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
  day        DATE NOT NULL,
  views      BIGINT NOT NULL DEFAULT 0,
  PRIMARY KEY (article_id, day)
);
