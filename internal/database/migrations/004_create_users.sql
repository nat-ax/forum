CREATE TABLE IF NOT EXISTS users (
    id         INTEGER PRIMARY KEY,
    email      TEXT UNIQUE NOT NULL,
    username   TEXT UNIQUE NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- TODO: Test data. Remove on release
INSERT OR IGNORE INTO users (id, email, username) VALUES
    (1, 'lion@forum.com', 'LiteraryLion');
