CREATE TABLE IF NOT EXISTS Schedules(
  id                INTEGER         PRIMARY KEY AUTOINCREMENT,
  NAME              VARCHAR(255)    NOT NULL CHECK(length(trim(NAME)) > 0),

  stream_id         INTEGER         NOT NULL REFERENCES Streams(id),

  recurrence    	TEXT            NOT NULL,

  start_date        TEXT            NOT NULL,
  end_date          TEXT            NOT NULL,

  start_time        TEXT            NOT NULL,
  end_time          TEXT            NOT NULL,
  timezone          TEXT            NOT NULL,

  enabled           BOOLEAN         NOT NULL DEFAULT TRUE,

  pre_padding_secs  INTEGER         NOT NULL DEFAULT 0,
  post_padding_secs INTEGER         NOT NULL DEFAULT 0,
  created_at        TIMESTAMP       NOT NULL DEFAULT current_timestamp,
  updated_at        TIMESTAMP       NOT NULL DEFAULT current_timestamp
);
