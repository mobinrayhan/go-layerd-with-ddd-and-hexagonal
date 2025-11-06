package v1

import (
	"github.com/gin-gonic/gin"
	"mobin.dev/internal/domains/note"
)

type NoteHandler struct {
	s *note.Service
}

func NewNoteHandler(s *note.Service) *NoteHandler {
	return &NoteHandler{s}
}

func (h NoteHandler) CreateNote(c *gin.Context) {

}
