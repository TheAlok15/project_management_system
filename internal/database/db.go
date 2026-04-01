package database

import (
	"log"
	"time"

	"github.com/TheAlok15/project_management_system/internal/configuration"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type GormDB struct {
	DB *gorm.DB
}

func NewConnection(cfg *configuration.Configuration) (*gorm.DB, error) {

	dsn := cfg.DBURL

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Connection dosnt stablished ", err)
	}

	sqlDB, err := db.DB()

	sqlDB.SetMaxIdleConns(10)

	sqlDB.SetMaxOpenConns(100)

	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}
