package app

import (
	"github.com/gin-gonic/gin"
	noteRouterV1 "mobin.dev/internal/domains/note/routes/v1"
	"mobin.dev/pkg/config"
)

func (a *App) Run() {
	router := gin.Default()

	v1 := router.Group("/v1")
	{
		noteRouterV1.RegisterNoteRouter(v1, a.NoteHandlerV1)
	}

	router.Run(":" + config.Get().PORT)
}
