CREATE SCHEMA IF NOT EXISTS analytics;

CREATE TABLE IF NOT EXISTS analytics.clicks (
  id SERIAL PRIMARY KEY,
  event_id VARCHAR(64) NOT NULL UNIQUE,
  short_code VARCHAR(8) NOT NULL,
  timestamp TIMESTAMPTZ NOT NULL,
  ip VARCHAR(40) NOT NULL,
  referrer TEXT,
  country_code VARCHAR(3),
  region TEXT,
  city TEXT
);

CREATE TABLE IF NOT EXISTS analytics.aggregates (
  short_code VARCHAR(8) PRIMARY KEY,
  total_clicks INT NOT NULL DEFAULT 0,
  last_update TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  referrer_counts JSONB NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX IF NOT EXISTS idx_analytics_clicks_short_code ON analytics.clicks (short_code);
CREATE INDEX IF NOT EXISTS idx_analytics_clicks_timestamp ON analytics.clicks (timestamp);
CREATE INDEX IF NOT EXISTS idx_analytics_clicks_short_code_timestamp ON analytics.clicks (short_code, timestamp DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_analytics_clicks_event_id ON analytics.clicks (event_id);
CREATE INDEX IF NOT EXISTS idx_analytics_aggregates_short_code ON analytics.aggregates (short_code);
CREATE INDEX IF NOT EXISTS idx_analytics_aggregates_short_code_last_update ON analytics.aggregates (short_code, last_update);
