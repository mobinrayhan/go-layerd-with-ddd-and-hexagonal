package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h NoteHandler) CreateNote(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Hello DI, DDD, HEXAGONAL"})
}
