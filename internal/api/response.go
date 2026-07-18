package api

import "time"

type ItemResponse struct {
	ItemID string `json:"itemId"`
	Qty    int    `json:"qty"`
}

type OrderResponse struct {
	OrderID      string         `json:"orderId"`
	CustomerID   string         `json:"customerId"`
	RestaurantID string         `json:"restaurantId"`
	Status       string         `json:"status"`
	LastUpdated  time.Time      `json:"lastUpdated"`
	Items         []ItemResponse `json:"items"`
}