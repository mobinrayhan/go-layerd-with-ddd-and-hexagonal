package v1

import "mobin.dev/internal/domains/note"

type NoteHandler struct {
	s *note.Service
}

func NewNoteHandler(s *note.Service) *NoteHandler {
	return &NoteHandler{s}
}
