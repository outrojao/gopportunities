package router

import (
	"github.com/outrojao/gopportunities/handler"

	"github.com/gin-gonic/gin"
)

func initializeRoutes(router *gin.Engine) {
	// Inicializa os handlers
	handler.InitializeHandler()
	// Grupo de rotas para a API com prefixo /api/v1
	api := router.Group("/api/v1")
	{
		api.GET("/opening", handler.ShowOpeningHandler)
		api.POST("/opening", handler.CreateOpeningHandler)
		api.DELETE("/opening", handler.DeleteOpeningHandler)
		api.PUT("/opening", handler.UpdateOpeningHandler)
		api.GET("/openings", handler.ListOpeningsHandler)
	}
}
