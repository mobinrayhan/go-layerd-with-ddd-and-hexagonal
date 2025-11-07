package app

import (
	"database/sql"

	note "mobin.dev/internal/domains/note"
	noteService "mobin.dev/internal/domains/note"
	noteHandlerV1 "mobin.dev/internal/domains/note/handler/v1"
	noteRepo "mobin.dev/internal/domains/note/repository"
)

type App struct {
	Db            *sql.DB
	NotesPgRepo   note.Repository
	NoteService   *noteService.Service
	NoteHandlerV1 *noteHandlerV1.NoteHandler
}

func NewApp(db *sql.DB) *App {
	noteRepo := noteRepo.NewPostgresNoteRepo(db)
	noteService := noteService.NewNoteService(noteRepo)
	noteHandlerV1 := noteHandlerV1.NewNoteHandler(noteService)

	return &App{
		Db:            db,
		NotesPgRepo:   noteRepo,
		NoteService:   noteService,
		NoteHandlerV1: noteHandlerV1,
	}
}
