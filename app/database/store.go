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
    album      TEXT    NOT NULL DEFAULT '',
    filename   TEXT    NOT NULL UNIQUE,
    created_at INTEGER NOT NULL
);
`

// DefaultPath returns the path to the shared database in the repository root.
// PORTFOLIO_DB overrides it. The repository root is found by walking up from
// the working directory until a go.work file is seen, so the path is the same
// whether a tool is started from the root, from app/, or from cli/.
func DefaultPath() string {
	if p := os.Getenv("PORTFOLIO_DB"); p != "" {
		return p
	}

	dir, err := os.Getwd()
	if err != nil {
		return filepath.Join("data", "portfolio.db")
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.work")); err == nil {
			return filepath.Join(dir, "data", "portfolio.db")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return filepath.Join("data", "portfolio.db")
}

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

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) GetPhoto(ctx context.Context, id int64) (*Photo, error) {
	var p Photo
	var ts int64

	err := s.db.QueryRowContext(ctx,
		`SELECT id, title, album, filename, created_at FROM photos WHERE id = ?`, id).
		Scan(&p.ID, &p.Title, &p.Album, &p.Filename, &ts)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil // not found: not an error, just nothing
	}
	if err != nil {
		return nil, err
	}
	p.CreatedAt = time.Unix(ts, 0)
	return &p, nil
}


// AddPhoto inserts p and returns it with ID and CreatedAt filled in.
// Filename must be unique; a duplicate returns the underlying SQLite error.
func (s *Store) AddPhoto(ctx context.Context, p Photo) (*Photo, error) {
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now()
	}

	var ts int64
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO photos (title, album, filename, created_at)
		 VALUES (?, ?, ?, ?)
		 RETURNING id, created_at`,
		p.Title, p.Album, p.Filename, p.CreatedAt.Unix()).
		Scan(&p.ID, &ts)
	if err != nil {
		return nil, err
	}

	p.CreatedAt = time.Unix(ts, 0)
	return &p, nil
}
