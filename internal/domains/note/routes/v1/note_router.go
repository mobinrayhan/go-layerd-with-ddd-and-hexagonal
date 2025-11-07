package v1

import (
	"github.com/gin-gonic/gin"
	noteHandlerV1 "mobin.dev/internal/domains/note/handler/v1"
)

func RegisterNoteRouter(rg *gin.RouterGroup, h *noteHandlerV1.NoteHandler) {

	notes := rg.Group("/notes")

	{
		notes.POST("/", h.CreateNote)
	}

}
