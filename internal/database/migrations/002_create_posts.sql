CREATE TABLE IF NOT EXISTS posts (
    id          INTEGER PRIMARY KEY, 
    title       TEXT NOT NULL,
    sub_title   TEXT, 
    content     TEXT, 
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
)
