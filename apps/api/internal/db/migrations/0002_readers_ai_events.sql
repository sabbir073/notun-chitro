-- Reader accounts, saved stories, web push, first-party events, AI usage.

CREATE TABLE readers (
  id            BIGSERIAL PRIMARY KEY,
  email         TEXT UNIQUE NOT NULL,
  name          TEXT NOT NULL,
  password_hash TEXT NOT NULL DEFAULT '',
  google_sub    TEXT UNIQUE,
  avatar_url    TEXT NOT NULL DEFAULT '',
  district_id   INT REFERENCES districts(id),
  upazila_id    INT REFERENCES upazilas(id),
  interests     INT[] NOT NULL DEFAULT '{}',   -- section ids
  is_active     BOOLEAN NOT NULL DEFAULT true,
  reset_token_hash TEXT,
  reset_expires_at TIMESTAMPTZ,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_login_at TIMESTAMPTZ
);

CREATE TABLE reader_sessions (
  token_hash TEXT PRIMARY KEY,
  reader_id  BIGINT NOT NULL REFERENCES readers(id) ON DELETE CASCADE,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ON reader_sessions(reader_id);

CREATE TABLE reader_saved (
  reader_id  BIGINT NOT NULL REFERENCES readers(id) ON DELETE CASCADE,
  article_id BIGINT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (reader_id, article_id)
);

CREATE TABLE reader_history (
  reader_id  BIGINT NOT NULL REFERENCES readers(id) ON DELETE CASCADE,
  article_id BIGINT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
  read_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (reader_id, article_id)
);
CREATE INDEX ON reader_history(reader_id, read_at DESC);

ALTER TABLE comments ADD CONSTRAINT comments_reader_fk FOREIGN KEY (reader_id) REFERENCES readers(id) ON DELETE SET NULL;

CREATE TABLE push_subscriptions (
  id         BIGSERIAL PRIMARY KEY,
  endpoint   TEXT UNIQUE NOT NULL,
  p256dh     TEXT NOT NULL,
  auth       TEXT NOT NULL,
  reader_id  BIGINT REFERENCES readers(id) ON DELETE SET NULL,
  district_id INT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_ok_at TIMESTAMPTZ
);

CREATE TABLE push_log (
  id         BIGSERIAL PRIMARY KEY,
  title      TEXT NOT NULL,
  url        TEXT NOT NULL DEFAULT '',
  sent       INT NOT NULL DEFAULT 0,
  failed     INT NOT NULL DEFAULT 0,
  created_by BIGINT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- First-party analytics: raw events for 90 days.
CREATE TABLE page_events (
  id         BIGSERIAL PRIMARY KEY,
  at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  type       TEXT NOT NULL,            -- view | read | share | search | push_click
  article_id BIGINT,
  path       TEXT NOT NULL DEFAULT '',
  referrer   TEXT NOT NULL DEFAULT '', -- host only
  source     TEXT NOT NULL DEFAULT '', -- direct | search | social | internal | other
  device     TEXT NOT NULL DEFAULT '', -- mobile | desktop | tablet
  session    TEXT NOT NULL DEFAULT ''
);
CREATE INDEX ON page_events(at);
CREATE INDEX ON page_events(article_id, at) WHERE article_id IS NOT NULL;

CREATE TABLE ai_usage (
  id         BIGSERIAL PRIMARY KEY,
  at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  feature    TEXT NOT NULL,
  model      TEXT NOT NULL,
  tokens_in  INT NOT NULL DEFAULT 0,
  tokens_out INT NOT NULL DEFAULT 0,
  cost_usd   NUMERIC(10,5) NOT NULL DEFAULT 0,
  user_id    BIGINT
);
CREATE INDEX ON ai_usage(at);

ALTER TABLE articles ADD COLUMN tts_key TEXT NOT NULL DEFAULT '';
ALTER TABLE articles ADD COLUMN tts_hash TEXT NOT NULL DEFAULT '';

-- "media" collides with the /media file path on the public site.
UPDATE sections SET slug='gonomadhyam' WHERE slug='media' AND NOT EXISTS (SELECT 1 FROM sections WHERE slug='gonomadhyam');
UPDATE menu_items SET url='/live-tv' WHERE label='লাইভ টিভি' AND url='/live';
