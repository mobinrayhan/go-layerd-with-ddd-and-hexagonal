package v1

import (
	"github.com/gin-gonic/gin"
	handlerV1 "mobin.dev/internal/domains/note/handler/v1"
)

func RegisterNoteRouter(rg *gin.RouterGroup, h *handlerV1.NoteHandler) {

	notes := rg.Group("/notes")

	{
		notes.POST("/", h.CreateNote)
	}

}
