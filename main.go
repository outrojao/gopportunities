package main

import (
	"github.com/outrojao/gopportunities/config"
	"github.com/outrojao/gopportunities/router"
) // Importa o package router

var (
	logger *config.Logger
)

func main() {
	logger = config.GetLogger("main")
	// Inicializa configurações
	err := config.Init()
	if err != nil {
		logger.Errorf("Erro ao inicializar configurações: %v", err)
		return
	}
	router.Initialize()
}
