package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

const schema = `
CREATE TABLE IF NOT EXISTS issues (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	reference     TEXT UNIQUE NOT NULL,
	summary       TEXT NOT NULL,
	description   TEXT DEFAULT '',
	priority      TEXT NOT NULL DEFAULT 'medium',
	state         TEXT NOT NULL DEFAULT 'backlog',
	due_date      TEXT DEFAULT '',
	created_at    DATETIME NOT NULL DEFAULT (datetime('now')),
	last_modified DATETIME NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS events (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	issue_id   INTEGER NOT NULL,
	event_type TEXT NOT NULL,
	old_value  TEXT DEFAULT '',
	new_value  TEXT DEFAULT '',
	field_name TEXT DEFAULT '',
	detail     TEXT DEFAULT '',
	created_at DATETIME NOT NULL DEFAULT (datetime('now')),
	FOREIGN KEY (issue_id) REFERENCES issues(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_issues_reference ON issues(reference);
CREATE INDEX IF NOT EXISTS idx_issues_state ON issues(state);
CREATE INDEX IF NOT EXISTS idx_events_issue_id ON events(issue_id);
`

// Open opens (or creates) the SQLite database at the given path and runs migrations.
func Open(dbPath string) (*sql.DB, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0750); err != nil {
		return nil, fmt.Errorf("creating db directory: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath+"?_foreign_keys=on&_journal_mode=WAL")
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("running migrations: %w", err)
	}

	return db, nil
}

// OpenInMemory opens an in-memory SQLite database. Useful for testing.
func OpenInMemory() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", ":memory:?_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("opening in-memory database: %w", err)
	}

	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("running migrations: %w", err)
	}

	return db, nil
}
