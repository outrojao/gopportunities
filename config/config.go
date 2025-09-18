package config

import (
	"errors"

	"gorm.io/gorm"
)

var (
	db     *gorm.DB // variável global para o banco de dados
	logger *Logger
)

func Init() error {
	return errors.New("Função Init não implementada")
}

func GetLogger(p string) (logger *Logger) {
	logger = NewLogger(p)
	return
}
