-- Links stories imported from the old WordPress site to their old address,
-- so old links redirect and the import can be run again safely.
CREATE TABLE legacy_articles (
  wp_id       BIGINT PRIMARY KEY,
  slug        TEXT NOT NULL,
  article_id  BIGINT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
  modified_at TIMESTAMPTZ NOT NULL,
  complete    BOOLEAN NOT NULL DEFAULT true, -- false: a photo could not be fetched, the next run tries again
  imported_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ON legacy_articles(slug);
CREATE INDEX ON legacy_articles(article_id);

CREATE TABLE legacy_media (
  url      TEXT PRIMARY KEY,
  media_id BIGINT NOT NULL REFERENCES media(id) ON DELETE CASCADE
);
