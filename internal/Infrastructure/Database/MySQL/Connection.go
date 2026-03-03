package mysql

import (
	config "github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Infrastructure/Config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func NewConnection(cfg *config.AppConfig) (*gorm.DB, error) {
	return gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{})
}
