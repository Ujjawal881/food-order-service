package models

import "time"

type Order struct {
	ID           uint        `gorm:"primaryKey"`
	OrderID      string      `gorm:"uniqueIndex;not null"`
	CustomerID   string      `gorm:"not null"`
	RestaurantID string      `gorm:"not null"`
	Status       string      `gorm:"default:Received"`
	Items         []OrderItem `gorm:"foreignKey:OrderID;references:OrderID"`
	LastUpdated  time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}