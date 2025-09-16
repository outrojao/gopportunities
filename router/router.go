package router

import "github.com/gin-gonic/gin"

func Initialize() {
	// cria um novo roteador Gin que inclui middleware padrão (logger e recuperação)
	r := gin.Default()
	// define uma rota GET para o caminho raiz "/"
	r.GET("/", func(c *gin.Context) { // c é o contexto da solicitação, usado para obter informações sobre a solicitação e enviar respostas
		// envia uma resposta JSON com status 200 (OK)
		c.JSON(200, gin.H{
			"message": "Hello, World!",
		})
	})
	r.Run(":8080") //http://localhost:8080
}
