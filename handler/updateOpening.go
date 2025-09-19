package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/outrojao/gopportunities/schemas"
)

func UpdateOpeningHandler(c *gin.Context) {
	request := UpdateOpeningRequest{}

	c.BindJSON(&request)

	if err := request.Validate(); err != nil {
		logger.Errorf("Erro na validação da requisição: %v", err)
		sendError(c, http.StatusBadRequest, err.Error())
		return
	}

	id := c.Query("id")
	if id == "" {
		sendError(c, http.StatusBadRequest, errParamsIsRequired("id", "queryParameter").Error())
		return
	}

	opening := schemas.Opening{}
	if err := db.First(&opening, "id = ?", id).Error; err != nil {
		logger.Errorf("Erro ao buscar a vaga: %v", err)
		sendError(c, http.StatusNotFound, "Vaga não encontrada")
		return
	}

	if request.Role != "" {
		opening.Role = request.Role
	}
	if request.Company != "" {
		opening.Company = request.Company
	}
	if request.Location != "" {
		opening.Location = request.Location
	}
	if request.Remote != nil {
		opening.Remote = *request.Remote
	}
	if request.Link != "" {
		opening.Link = request.Link
	}
	if request.Salary > 0 {
		opening.Salary = request.Salary
	}

	if err := db.Save(&opening).Error; err != nil {
		logger.Errorf("Erro ao atualizar a vaga: %v", err)
		sendError(c, http.StatusInternalServerError, "Erro ao atualizar a vaga")
		return
	}

	sendSuccess(c, "update_opening", nil)
}
