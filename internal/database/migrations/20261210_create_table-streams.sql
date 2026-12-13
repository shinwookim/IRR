CREATE TABLE IF NOT EXISTS Streams(
    id          INTEGER         PRIMARY KEY AUTOINCREMENT,
    NAME        VARCHAR(255)    NOT NULL CHECK(length(trim(NAME)) > 0),
    stream_url  VARCHAR(2048)   NOT NULL CHECK(length(trim(stream_url)) > 0),
    created_at  TIMESTAMP       NOT NULL DEFAULT current_timestamp,
    updated_at  TIMESTAMP       NOT NULL DEFAULT current_timestamp
)
