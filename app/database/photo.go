package database

import "time"

type Photo struct {
	ID        int64
	Title     string
	Filename  string
	CreatedAt time.Time
}
