package adapter

import (
	"context"
	"database/sql"

	"mobin.dev/internal/domains/note"
)

type PostgresNoteRepo struct {
	db *sql.DB
}

func NewPostgresNoteRepo(db *sql.DB) note.Repository {
	return &PostgresNoteRepo{db: db}
}

func (c PostgresNoteRepo) Create(ctx context.Context, n *note.Note) error {
	return nil
}
