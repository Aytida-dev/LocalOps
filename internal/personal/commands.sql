CREATE TABLE IF NOT EXISTS commands (
    session_id INTEGER PRIMARY KEY REFERENCES sessions(id),
    body TEXT NOT NULL
);
