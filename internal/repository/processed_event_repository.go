package repository

import (
	"time"

	"github.com/Ujjawal881/food-order-service/internal/models"
	"gorm.io/gorm"
)

type ProcessedEventRepository struct {
	db *gorm.DB
}

func NewProcessedEventRepository(db *gorm.DB) *ProcessedEventRepository {
	return &ProcessedEventRepository{
		db: db,
	}
}

// Returns true if the event has already been processed.
func (r *ProcessedEventRepository) IsProcessed(eventID string) (bool, error) {

	var count int64

	err := r.db.
		Model(&models.ProcessedEvent{}).
		Where("event_id = ?", eventID).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// Marks an event as processed.
func (r *ProcessedEventRepository) MarkProcessed(eventID, eventType string) error {

	event := models.ProcessedEvent{
		EventID:     eventID,
		EventType:   eventType,
		ProcessedAt: time.Now(),
	}

	return r.db.Create(&event).Error
}