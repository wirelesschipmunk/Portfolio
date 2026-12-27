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
    title      TEXT    NOT NULL UNIQUE,
    album      TEXT    NOT NULL DEFAULT '',
    filename   TEXT    NOT NULL,
    path       TEXT    NOT NULL,
    created_at INTEGER NOT NULL,
    rating     INTEGER NOT NULL DEFAULT 0,
    date       INTEGER NOT NULL DEFAULT 0,
    description TEXT   NOT NULL DEFAULT ''
);
`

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

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func migrate(db *sql.DB) error {
	if err := addColumnIfMissing(db, "photos", "path", `path TEXT NOT NULL DEFAULT ''`); err != nil {
		return err
	}
	if _, err := db.Exec(`UPDATE photos SET path = filename WHERE path = ''`); err != nil {
		return err
	}
	if err := addColumnIfMissing(db, "photos", "rating", `rating INTEGER NOT NULL DEFAULT 0`); err != nil {
		return err
	}
	if err := addColumnIfMissing(db, "photos", "date", `date INTEGER NOT NULL DEFAULT 0`); err != nil {
		return err
	}
	if err := addColumnIfMissing(db, "photos", "description", `description TEXT NOT NULL DEFAULT ''`); err != nil {
		return err
	}
	_, err := db.Exec(`UPDATE photos SET date = created_at WHERE date = 0`)
	return err
}

func addColumnIfMissing(db *sql.DB, table, column, definition string) error {
	has, err := hasColumn(db, table, column)
	if err != nil || has {
		return err
	}
	_, err = db.Exec(`ALTER TABLE photos ADD COLUMN ` + definition)
	return err
}

func hasColumn(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query(`SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return false, err
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}

func (s *Store) Close() error {
	return s.db.Close()
}

func scanPhoto(scan func(dest ...any) error) (Photo, error) {
	var p Photo
	var createdAt, date int64

	if err := scan(&p.ID, &p.Title, &p.Album, &p.Filename, &p.Path, &createdAt, &p.Rating, &date, &p.Description); err != nil {
		return Photo{}, err
	}

	p.CreatedAt = time.Unix(createdAt, 0)
	if date == 0 {
		date = createdAt
	}
	p.Date = time.Unix(date, 0)
	return p, nil
}

func (s *Store) GetPhoto(ctx context.Context, id int64) (*Photo, error) {
	p, err := scanPhoto(func(dest ...any) error {
		return s.db.QueryRowContext(ctx,
			`SELECT id, title, album, filename, path, created_at, rating, date, description FROM photos WHERE id = ?`, id).
			Scan(dest...)
	})

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) AddPhoto(ctx context.Context, p Photo) (*Photo, error) {
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now()
	}
	if p.Date.IsZero() {
		p.Date = p.CreatedAt
	}

	var createdAt, date int64
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO photos (title, album, filename, path, created_at, rating, date, description)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		 RETURNING id, created_at, date`,
		p.Title, p.Album, p.Filename, p.Path, p.CreatedAt.Unix(), p.Rating, p.Date.Unix(), p.Description).
		Scan(&p.ID, &createdAt, &date)
	if err != nil {
		return nil, err
	}

	p.CreatedAt = time.Unix(createdAt, 0)
	p.Date = time.Unix(date, 0)
	return &p, nil
}

func (s *Store) EditPhoto(ctx context.Context, p Photo) (*Photo, error) {
	var createdAt, date int64
	var dateUnix int64
	if !p.Date.IsZero() {
		dateUnix = p.Date.Unix()
	}

	err := s.db.QueryRowContext(ctx,
		`UPDATE photos
		 SET title = ?, album = ?, filename = ?, path = ?, rating = ?, description = ?,
		     date = CASE WHEN ? = 0 THEN date ELSE ? END
		 WHERE id = ?
		 RETURNING id, created_at, rating, date`,
		p.Title, p.Album, p.Filename, p.Path, p.Rating, p.Description, dateUnix, dateUnix, p.ID).
		Scan(&p.ID, &createdAt, &p.Rating, &date)
	if err != nil {
		return nil, err
	}

	p.CreatedAt = time.Unix(createdAt, 0)
	p.Date = time.Unix(date, 0)
	return &p, nil
}

func (s *Store) ListPhotos(ctx context.Context) ([]Photo, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, title, album, filename, path, created_at, rating, date, description FROM photos ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var photos []Photo
	for rows.Next() {
		p, err := scanPhoto(rows.Scan)
		if err != nil {
			return nil, err
		}
		photos = append(photos, p)
	}
	return photos, rows.Err()
}

func (s *Store) DeletePhoto(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM photos WHERE id = ?`, id)
	return err
}
