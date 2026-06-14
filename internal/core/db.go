package core

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/DAlba-sudo/plannedspend/internal/types"
)

var (
	DB *gorm.DB
)

func InitializeDatabase(connStr string) error {
	db, err := gorm.Open(postgres.Open(connStr), &gorm.Config{
		Logger: logger.Discard,
	})
	if err != nil {
		return err
	}

	DB = db

	tx := DB.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"")
	if tx.Error != nil {
		return tx.Error
	}

	DB.AutoMigrate(
		&types.User{},
	)
	return nil
}
