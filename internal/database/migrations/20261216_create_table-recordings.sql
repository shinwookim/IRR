CREATE TABLE IF NOT EXISTS Recordings(
  id                INTEGER         PRIMARY KEY AUTOINCREMENT,
  NAME              VARCHAR(255)    NOT NULL CHECK(length(trim(NAME)) > 0),

  stream_id         INTEGER         NOT NULL REFERENCES Streams(id),
  schedule_id       INTEGER         NOT NULL REFERENCES Schedules(id),

  status            TEXT            NOT NULL DEFAULT 'scheduled' CHECK(status IN('scheduled', 'starting', 'recording', 'failed', 'completed')),

  timezone          TEXT            NOT NULL,

  scheduled_start   TIMESTAMP       NOT NULL,
  scheduled_end     TIMESTAMP       NOT NULL,

  actual_start      TIMESTAMP,
  actual_end        TIMESTAMP,

  file_path         VARCHAR(4096),
  file_size         INTEGER,

  error             TEXT,

  created_at        TIMESTAMP       NOT NULL DEFAULT current_timestamp,
  updated_at        TIMESTAMP       NOT NULL DEFAULT current_timestamp
);

CREATE UNIQUE INDEX idx_recordings_schedule_start ON recordings(schedule_id, scheduled_start);
