CREATE TABLE IF NOT EXISTS posts (
    id          INTEGER PRIMARY KEY, 
    title       TEXT NOT NULL,
    sub_title   TEXT, 
    text        TEXT, 
    likes       INTEGER NOT NULL DEFAULT 0,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
)
