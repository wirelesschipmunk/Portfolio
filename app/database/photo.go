package database

import "time"

type Photo struct {
	ID        int64
	Title     string
	Album     string
	Path      string
	Filename  string
	CreatedAt time.Time
}
