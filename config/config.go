package config

import (
	"fmt"

	"gorm.io/gorm"
)

var (
	db     *gorm.DB // variável global para o banco de dados
	logger *Logger
)

func Init() error {
	var err error

	//Inicializando sqlite
	db, err = InitializeSQLite()
	if err != nil {
		return fmt.Errorf("falha ao inicializar SQLite: %v", err)
	}

	return nil
}

func GetSQLite() *gorm.DB {
	return db
}

func GetLogger(p string) *Logger {
	logger = NewLogger(p)
	return logger
}
