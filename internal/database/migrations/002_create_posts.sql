CREATE TABLE IF NOT EXISTS posts (
    id          INTEGER PRIMARY KEY, 
    title       TEXT NOT NULL,
    sub_title   TEXT, 
    text        TEXT, 
    likes       INTEGER,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
)
