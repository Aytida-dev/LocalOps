CREATE TABLE users (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE COLLATE NOCASE,
    owner TEXT NOT NULL UNIQUE DEFAULT (lower(hex(randomblob(16)))),
    created_ms INTEGER NOT NULL
);
CREATE TABLE settings (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    active_user INTEGER NOT NULL REFERENCES users(id)
);
CREATE TABLE sessions (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id),
    lab TEXT NOT NULL,
    container_id TEXT NOT NULL UNIQUE,
    started_ms INTEGER NOT NULL,
    ended_ms INTEGER,
    mode TEXT NOT NULL CHECK(mode IN ('interactive','detached'))
);
CREATE INDEX sessions_by_user ON sessions(user_id, lab, started_ms);
CREATE TABLE attempts (
    id INTEGER PRIMARY KEY,
    session_id INTEGER NOT NULL REFERENCES sessions(id),
    submitted_ms INTEGER NOT NULL,
    elapsed_ms INTEGER NOT NULL CHECK(elapsed_ms >= 0),
    passed INTEGER NOT NULL CHECK(passed IN (0,1))
);
CREATE INDEX attempts_by_session ON attempts(session_id, submitted_ms);
CREATE VIEW history AS
    SELECT a.id, s.user_id, s.lab, s.id AS session_id, s.started_ms,
           a.submitted_ms, a.elapsed_ms, a.passed
    FROM sessions s JOIN attempts a ON a.session_id = s.id;
CREATE TABLE completions (
    user_id INTEGER NOT NULL REFERENCES users(id),
    lab TEXT NOT NULL,
    first_pass_ms INTEGER,
    PRIMARY KEY(user_id,lab)
);
CREATE TABLE bookmarks (
    user_id INTEGER NOT NULL REFERENCES users(id),
    lab TEXT NOT NULL,
    created_ms INTEGER NOT NULL,
    PRIMARY KEY(user_id,lab)
);
CREATE TABLE notes (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id),
    lab TEXT NOT NULL,
    body TEXT NOT NULL,
    created_ms INTEGER NOT NULL,
    updated_ms INTEGER NOT NULL
);
CREATE INDEX notes_by_lab ON notes(user_id,lab,updated_ms);
PRAGMA user_version=2;
