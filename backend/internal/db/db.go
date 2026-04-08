package db

import (
	"fmt"

	"feedsystem_new/internal/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func New(cfg config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.MySQLUser,
		cfg.MySQLPass,
		cfg.MySQLHost,
		cfg.MySQLPort,
		cfg.MySQLDB,
	)
	return gorm.Open(mysql.Open(dsn), &gorm.Config{})
}
