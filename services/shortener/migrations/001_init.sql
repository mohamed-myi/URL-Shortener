CREATE SCHEMA IF NOT EXISTS shortener;

CREATE TABLE IF NOT EXISTS shortener.urls (
  id SERIAL PRIMARY KEY,
  short_code VARCHAR(8) UNIQUE NOT NULL,
  long_url TEXT UNIQUE NOT NULL,
  created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_shortener_urls_short_code ON shortener.urls (short_code);
CREATE INDEX IF NOT EXISTS idx_shortener_urls_long_url ON shortener.urls (long_url);
