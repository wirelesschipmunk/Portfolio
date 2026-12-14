package database

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct{ db *sql.DB }

const schema = `
CREATE TABLE IF NOT EXISTS photos (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    title      TEXT    NOT NULL,
    filename   TEXT    NOT NULL UNIQUE,
    created_at INTEGER NOT NULL
);
`

func OpenStore(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	dsn := path + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(schema); err != nil { // first Exec creates the file
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) GetPhoto(ctx context.Context, id int64) (*Photo, error) {
	var p Photo
	var ts int64

	err := s.db.QueryRowContext(ctx,
		`SELECT id, title, filename, created_at FROM photos WHERE id = ?`, id).
		Scan(&p.ID, &p.Title, &p.Filename, &ts)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil // not found: not an error, just nothing
	}
	if err != nil {
		return nil, err
	}
	p.CreatedAt = time.Unix(ts, 0)
	return &p, nil
}
