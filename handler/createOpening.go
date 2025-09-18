package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/outrojao/gopportunities/schemas"
)

func CreateOpeningHandler(c *gin.Context) {
	request := CreateOpeningRequest{}

	c.BindJSON(&request)

	if err := request.Validate(); err != nil {
		logger.Errorf("Erro ao validar requisição: %v", err.Error())
		sendError(c, http.StatusBadRequest, err.Error())
		return
	}

	opening := schemas.Opening{
		Role:     request.Role,
		Company:  request.Company,
		Location: request.Location,
		Remote:   *request.Remote,
		Link:     request.Link,
		Salary:   request.Salary,
	}

	if err := db.Create(&opening).Error; err != nil {
		logger.Errorf("Erro ao criar vaga: %v", err.Error())
		sendError(c, http.StatusInternalServerError, "Erro ao criar vaga")
		return
	}

	sendSuccess(c, "create_opening", opening)
}
