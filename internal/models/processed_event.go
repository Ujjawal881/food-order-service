package models

import "time"

type ProcessedEvent struct {
	ID          uint      `gorm:"primaryKey"`
	EventID     string    `gorm:"uniqueIndex;not null"`
	EventType   string    `gorm:"not null"`
	ProcessedAt time.Time
}