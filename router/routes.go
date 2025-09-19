package router

import (
	"github.com/gin-gonic/gin"
	docs "github.com/outrojao/gopportunities/docs"
	"github.com/outrojao/gopportunities/handler"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func initializeRoutes(router *gin.Engine) {
	// Inicializa os handlers
	handler.InitializeHandler()
	basePath := "/api/v1"
	docs.SwaggerInfo.BasePath = basePath
	// Grupo de rotas para a API com prefixo /api/v1
	api := router.Group(basePath)
	{
		api.GET("/opening", handler.ShowOpeningHandler)
		api.POST("/opening", handler.CreateOpeningHandler)
		api.DELETE("/opening", handler.DeleteOpeningHandler)
		api.PUT("/opening", handler.UpdateOpeningHandler)
		api.GET("/openings", handler.ListOpeningsHandler)
	}

	// Configuração do Swagger
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
}
