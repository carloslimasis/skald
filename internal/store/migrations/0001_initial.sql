-- Initial schema for skald: entries, tags, links and an FTS5 search index.

CREATE TABLE entries (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    occurred_at TEXT NOT NULL,
    category    TEXT NOT NULL,
    impact      TEXT NOT NULL DEFAULT '',
    project     TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL
);

CREATE INDEX idx_entries_occurred_at ON entries (occurred_at);
CREATE INDEX idx_entries_category ON entries (category);
CREATE INDEX idx_entries_project ON entries (project);

CREATE TABLE tags (
    id   INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE entry_tags (
    entry_id INTEGER NOT NULL REFERENCES entries (id) ON DELETE CASCADE,
    tag_id   INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    PRIMARY KEY (entry_id, tag_id)
);

CREATE INDEX idx_entry_tags_tag_id ON entry_tags (tag_id);

CREATE TABLE links (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    entry_id INTEGER NOT NULL REFERENCES entries (id) ON DELETE CASCADE,
    label    TEXT NOT NULL DEFAULT '',
    url      TEXT NOT NULL
);

CREATE INDEX idx_links_entry_id ON links (entry_id);

-- Full-text search over the searchable columns of entries. External-content
-- table keeps storage lean; triggers below keep it in sync.
CREATE VIRTUAL TABLE entries_fts USING fts5 (
    title,
    description,
    impact,
    project,
    content='entries',
    content_rowid='id'
);

CREATE TRIGGER entries_ai AFTER INSERT ON entries BEGIN
    INSERT INTO entries_fts (rowid, title, description, impact, project)
    VALUES (new.id, new.title, new.description, new.impact, new.project);
END;

CREATE TRIGGER entries_ad AFTER DELETE ON entries BEGIN
    INSERT INTO entries_fts (entries_fts, rowid, title, description, impact, project)
    VALUES ('delete', old.id, old.title, old.description, old.impact, old.project);
END;

CREATE TRIGGER entries_au AFTER UPDATE ON entries BEGIN
    INSERT INTO entries_fts (entries_fts, rowid, title, description, impact, project)
    VALUES ('delete', old.id, old.title, old.description, old.impact, old.project);
    INSERT INTO entries_fts (rowid, title, description, impact, project)
    VALUES (new.id, new.title, new.description, new.impact, new.project);
END;
