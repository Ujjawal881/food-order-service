package api

import (
	"net/http"

	"github.com/Ujjawal881/food-order-service/internal/database"
	"github.com/Ujjawal881/food-order-service/internal/repository"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	orderRepo *repository.OrderRepository
}

func NewHandler() *Handler {
	return &Handler{
		orderRepo: repository.NewOrderRepository(database.DB),
	}
}

func (h *Handler) GetOrders(c *gin.Context) {
	orders, err := h.orderRepo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to fetch orders",
		})
		return
	}

	response := make([]OrderResponse, 0, len(orders))

	for _, order := range orders {
		items := make([]ItemResponse, 0, len(order.Items))

		for _, item := range order.Items {
			items = append(items, ItemResponse{
				ItemID: item.ItemID,
				Qty:    item.Quantity,
			})
		}

		response = append(response, OrderResponse{
			OrderID:      order.OrderID,
			CustomerID:   order.CustomerID,
			RestaurantID: order.RestaurantID,
			Status:       order.Status,
			LastUpdated:  order.LastUpdated,
			Items:        items,
		})
	}

	c.JSON(http.StatusOK, response)
}