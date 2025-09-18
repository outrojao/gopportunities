package config

import (
	"os"

	"github.com/outrojao/gopportunities/schemas"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func InitializeSQLite() (*gorm.DB, error) {
	logger := GetLogger("sqlite")
	dbPath := "./db/main.db"

	_, err := os.Stat(dbPath)
	if os.IsNotExist(err) {
		logger.Info("Banco de dados SQLite não encontrado. Criando novo banco de dados.")
		err = os.MkdirAll("./db", os.ModePerm)
		if err != nil {
			logger.Errorf("Erro ao criar diretório para o banco de dados SQLite: %v", err)
			return nil, err
		}
		file, err := os.Create(dbPath)
		if err != nil {
			logger.Errorf("Erro ao criar arquivo do banco de dados SQLite: %v", err)
			return nil, err
		}
		file.Close()
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		logger.Errorf("Erro ao conectar ao banco de dados SQLite: %v", err)
		return nil, err
	}
	err = db.AutoMigrate(&schemas.Opening{})
	if err != nil {
		logger.Errorf("Erro ao migrar o banco de dados SQLite: %v", err)
		return nil, err
	}
	return db, nil
}
