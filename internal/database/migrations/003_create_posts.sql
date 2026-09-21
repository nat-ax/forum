CREATE TABLE IF NOT EXISTS posts (
    id          INTEGER PRIMARY KEY, 
    title       TEXT NOT NULL,
    content     TEXT, 
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
)
