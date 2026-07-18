package service

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/Ujjawal881/food-order-service/internal/events"
	"github.com/Ujjawal881/food-order-service/internal/models"
	"github.com/Ujjawal881/food-order-service/internal/repository"
)

type OrderService struct {
	repo *repository.OrderRepository
}

func NewOrderService(repo *repository.OrderRepository) *OrderService {
	return &OrderService{
		repo: repo,
	}
}

func (s *OrderService) CreateOrder(payload events.OrderCreatePayload) (string, error) {

	// ----------------------------
	// Validate Payload
	// ----------------------------

	if payload.CustomerID == "" {
		return "", errors.New("customerId is required")
	}

	if payload.RestaurantID == "" {
		return "", errors.New("restaurantId is required")
	}

	if len(payload.Items) == 0 {
		return "", errors.New("order must contain at least one item")
	}

	for _, item := range payload.Items {
		if item.ItemID == "" {
			return "", errors.New("itemId is required")
		}

		if item.Qty <= 0 {
			return "", errors.New("quantity must be greater than zero")
		}
	}

	tx := s.repo.DB().Begin()
	if tx.Error != nil {
		return "", tx.Error
	}

	orderID := uuid.NewString()

	order := &models.Order{
		OrderID:      orderID,
		CustomerID:   payload.CustomerID,
		RestaurantID: payload.RestaurantID,
		Status:       "Received",
		LastUpdated:  time.Now(),
	}

	if err := tx.Create(order).Error; err != nil {
		tx.Rollback()
		return "", err
	}

	var items []models.OrderItem

	for _, item := range payload.Items {
		items = append(items, models.OrderItem{
			OrderID:  orderID,
			ItemID:   item.ItemID,
			Quantity: item.Qty,
		})
	}

	if err := tx.Create(&items).Error; err != nil {
		tx.Rollback()
		return "", err
	}

	if err := tx.Commit().Error; err != nil {
		return "", err
	}

	return orderID, nil
}

func (s *OrderService) UpdateStatus(payload events.OrderStatusUpdatePayload) error {

	if payload.OrderID == "" {
		return errors.New("orderId is required")
	}

	if payload.Status == "" {
		return errors.New("status is required")
	}

	order, err := s.repo.FindByOrderID(payload.OrderID)
	if err != nil {
		return err
	}

	if !isValidTransition(order.Status, payload.Status) {
		return errors.New("invalid status transition")
	}

	order.Status = payload.Status
	order.LastUpdated = time.Now()

	return s.repo.Update(order)
}

func (s *OrderService) UpdateItems(payload events.OrderItemsUpdatePayload) error {

	if payload.OrderID == "" {
		return errors.New("orderId is required")
	}

	if len(payload.Items) == 0 {
		return errors.New("items cannot be empty")
	}

	order, err := s.repo.FindByOrderID(payload.OrderID)
	if err != nil {
		return err
	}

	if err := s.repo.DeleteItems(payload.OrderID); err != nil {
		return err
	}

	var items []models.OrderItem

	for _, item := range payload.Items {

		if item.ItemID == "" {
			return errors.New("itemId is required")
		}

		if item.Qty <= 0 {
			return errors.New("quantity must be greater than zero")
		}

		items = append(items, models.OrderItem{
			OrderID:  payload.OrderID,
			ItemID:   item.ItemID,
			Quantity: item.Qty,
		})
	}

	if err := s.repo.AddItems(items); err != nil {
		return err
	}

	order.LastUpdated = time.Now()

	return s.repo.Update(order)
}

func isValidTransition(current, next string) bool {

	switch current {

	case "Received":
		return next == "Preparing" || next == "Cancelled"

	case "Preparing":
		return next == "Complete" || next == "Cancelled"

	case "Complete":
		return false

	case "Cancelled":
		return false

	default:
		return false
	}
}