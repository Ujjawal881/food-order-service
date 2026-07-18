package events

type OrderStatusUpdatePayload struct {
	OrderID string `json:"orderId"`
	Status  string `json:"status"`
}

type OrderItemsUpdatePayload struct {
	OrderID string `json:"orderId"`
	Items   []Item `json:"items"`
}