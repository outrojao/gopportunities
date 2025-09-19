package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/outrojao/gopportunities/schemas"
)

func ListOpeningsHandler(c *gin.Context) {
	openings := []schemas.Opening{}

	if err := db.Find(&openings).Error; err != nil {
		sendError(c, http.StatusInternalServerError, "erro ao listar vagas")
		return
	}

	sendSuccess(c, "list_openings", openings)
}
