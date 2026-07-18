package models

import "time"

type OrderItem struct {
	ID        uint      `gorm:"primaryKey"`
	OrderID   string    `gorm:"index;not null"`
	ItemID    string    `gorm:"not null"`
	Quantity  int       `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}