package database

import (
	"fmt"

	"github.com/Ujjawal881/food-order-service/internal/config"
	"github.com/Ujjawal881/food-order-service/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect(cfg *config.Config) error {

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.Port,
		cfg.Database.SSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}

	DB = db

	err = DB.AutoMigrate(
		&models.Order{},
		&models.OrderItem{},
		&models.ProcessedEvent{},
		&models.EventHistory{},
	)

	if err != nil {
		return err
	}

	return nil
}