package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func initializeRoutes(router *gin.Engine) {
	// Grupo de rotas para a API com prefixo /api/v1
	api := router.Group("/api/v1")
	{
		api.GET("/opening", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "GET opening",
			})
		})
	}
}
