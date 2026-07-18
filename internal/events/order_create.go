package events

type Item struct {
	ItemID string `json:"itemId"`
	Qty    int    `json:"qty"`
}

type OrderCreatePayload struct {
	CustomerID   string `json:"customerId"`
	RestaurantID string `json:"restaurantId"`
	Items        []Item `json:"items"`
}