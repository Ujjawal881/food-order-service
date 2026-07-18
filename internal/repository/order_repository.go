package repository

import (
	"github.com/Ujjawal881/food-order-service/internal/models"
	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

func (r *OrderRepository) Create(order *models.Order) error {
	return r.db.Create(order).Error
}

func (r *OrderRepository) FindByOrderID(orderID string) (*models.Order, error) {

	var order models.Order

	err := r.db.
		Preload("Items").
		Where("order_id = ?", orderID).
		First(&order).Error

	if err != nil {
		return nil, err
	}

	return &order, nil
}

func (r *OrderRepository) Update(order *models.Order) error {
	return r.db.Save(order).Error
}

func (r *OrderRepository) DeleteItems(orderID string) error {
	return r.db.
		Where("order_id = ?", orderID).
		Delete(&models.OrderItem{}).Error
}

func (r *OrderRepository) AddItems(items []models.OrderItem) error {
	return r.db.Create(&items).Error
}

func (r *OrderRepository) List() ([]models.Order, error) {

	var orders []models.Order

	err := r.db.
		Preload("Items").
		Find(&orders).Error

	return orders, err
}

// Expose the underlying GORM DB for transactions
func (r *OrderRepository) DB() *gorm.DB {
	return r.db
}