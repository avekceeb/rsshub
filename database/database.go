package database

import (
	"fmt"
	"log"
	"rsshub/models"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase(cfg *models.AppSettings) {
	var err error
	if cfg.DbSqlitePath != "" {
		DB, err = gorm.Open(sqlite.Open(cfg.DbSqlitePath), &gorm.Config{})
	} else {
		dsn := fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Shanghai",
			cfg.DbHost, cfg.DbUser, cfg.DbPassword, cfg.DbName, cfg.DbPort)
		DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	}
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	DB = DB.Debug() // TODO: via switcher
	log.Println("Database connected successfully!")
}
