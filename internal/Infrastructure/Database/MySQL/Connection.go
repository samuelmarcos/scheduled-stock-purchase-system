package mysql

import (
	config "github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Infrastructure/Config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type MySQLConnection struct {
	Config *config.AppConfig
	DB     *gorm.DB
}

func NewMySQLConnection(db *gorm.DB, config *config.AppConfig) (*MySQLConnection, error) {
	db, err := gorm.Open(mysql.Open(config.DatabaseHost), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return &MySQLConnection{DB: db, Config: config}, nil

}
