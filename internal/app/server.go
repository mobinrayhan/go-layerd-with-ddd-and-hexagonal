package app

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	noteService "mobin.dev/internal/domains/note"
	noteAdapter "mobin.dev/internal/domains/note/adapter"
	noteHandlerV1 "mobin.dev/internal/domains/note/handler/v1"
	noteRouterV1 "mobin.dev/internal/domains/note/routes/v1"
)

func RunServer(db *sql.DB) {
	router := gin.Default()

	// Initialize adapters (repositories)
	noteRepo := noteAdapter.NewPostgresNoteRepo(&sql.DB{})

	//  Initialize services
	noteSrv := noteService.NewNoteService(noteRepo)

	//  Initialize Handler
	noteHandlerV1 := noteHandlerV1.NewNoteHandler(noteSrv)

	// V1 -> All Routes
	routeV1 := router.Group("/v1")
	{

		noteRouterV1.RegisterNoteRouter(routeV1, noteHandlerV1)
	}

	// V2 -> All Routes
	// routesV2 := router.Group("/v2")

	router.Run(":4000")
}
