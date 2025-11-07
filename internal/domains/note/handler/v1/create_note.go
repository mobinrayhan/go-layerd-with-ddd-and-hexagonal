package v1

import (
	"net/http"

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
	c.JSON(http.StatusOK, gin.H{"message": "Hello DI, DDD, HEXAGONAL"})
}
