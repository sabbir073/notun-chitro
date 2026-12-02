-- The site font is now Noto Serif Bengali by default. Move saved rows that
-- still hold the previous default; any other choice made in the CMS is kept.
UPDATE settings SET value = '"noto_serif"'::jsonb, updated_at = now()
WHERE key IN ('font_heading', 'font_body') AND value = '"hind"'::jsonb;
