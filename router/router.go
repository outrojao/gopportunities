package router

import "github.com/gin-gonic/gin"

func Initialize() {
	// cria um novo roteador Gin que inclui middleware padrão (logger e recuperação)
	r := gin.Default()

	// inicializa as rotas
	initializeRoutes(r)

	// inicia o servidor na porta 8080
	r.Run(":8080") //http://localhost:8080
}
