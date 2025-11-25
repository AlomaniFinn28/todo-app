package database

import (
	"fmt"
	"log"

	"github.com/sugeng/todo-app/config"
	"github.com/sugeng/todo-app/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Remove password check since it can be empty for local development
	if cfg.DBHost == "" || cfg.DBUser == "" || cfg.DBName == "" || cfg.DBPort == "" {
		log.Fatalf("Database configuration is incomplete. Please check the configuration file")
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err = DB.AutoMigrate(&models.ToDo{}); err != nil {
		log.Fatalf("Error during migration: %v", err)
	} else {
		fmt.Println("Migration Successful")
	}

	fmt.Println("Successfully connected to MySQL database")
}
