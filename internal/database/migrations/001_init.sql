CREATE TABLE IF NOT EXISTS streams (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT NOT NULL CHECK (length(trim(name)) > 0),
    stream_url  TEXT NOT NULL CHECK (length(trim(stream_url)) > 0),
    source_type TEXT NOT NULL DEFAULT 'auto'
                CHECK (source_type IN ('auto', 'http', 'hls', 'icecast', 'shoutcast')),
    created_at  TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP ,
    updated_at  TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_streams_enabled ON streams(enabled);
CREATE UNIQUE INDEX IF NOT EXISTS idx_streams_name_unique ON streams(name COLLATE NOCASE);
