-- Short-lived keys that let the old WordPress site send its stories here.
CREATE TABLE import_keys (
  key_hash   TEXT PRIMARY KEY,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
