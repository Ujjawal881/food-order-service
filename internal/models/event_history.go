package models

import "time"

type EventHistory struct {
	ID        uint      `gorm:"primaryKey"`
	EventID   string    `gorm:"index;not null"`
	OrderID   string    `gorm:"index;not null"`
	EventType string    `gorm:"not null"`
	Payload   string    `gorm:"type:text"`
	CreatedAt time.Time
}