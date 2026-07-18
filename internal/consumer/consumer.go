package consumer

import (
	"context"
	"encoding/json"

	"github.com/Ujjawal881/food-order-service/internal/database"
	"github.com/Ujjawal881/food-order-service/internal/events"
	"github.com/Ujjawal881/food-order-service/internal/logger"
	"github.com/Ujjawal881/food-order-service/internal/queue"
	"github.com/Ujjawal881/food-order-service/internal/repository"
	"github.com/Ujjawal881/food-order-service/internal/service"

	"go.uber.org/zap"
)

func Start(ctx context.Context) error {

	orderRepo := repository.NewOrderRepository(database.DB)
	orderService := service.NewOrderService(orderRepo)
	processedRepo := repository.NewProcessedEventRepository(database.DB)

	msgs, err := queue.Channel.Consume(
		"order.events",
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	go func() {
		for {
			select {

			case <-ctx.Done():
				return

			case msg := <-msgs:

				var event events.Event

				// ----------------------------
				// Parse Event
				// ----------------------------

				if err := json.Unmarshal(msg.Body, &event); err != nil {
					logger.Log.Error("Invalid event JSON", zap.Error(err))
					_ = msg.Nack(false, false)
					continue
				}

				// ----------------------------
				// Validate Event Envelope
				// ----------------------------

				if event.EventID == "" || event.EventType == "" {
					logger.Log.Error("Invalid event envelope")
					_ = msg.Nack(false, false)
					continue
				}

				// ----------------------------
				// Idempotency Check
				// ----------------------------

				processed, err := processedRepo.IsProcessed(event.EventID)
				if err != nil {
					logger.Log.Error("Failed to check processed event", zap.Error(err))
					_ = msg.Nack(false, true)
					continue
				}

				if processed {
					logger.Log.Info(
						"Duplicate event ignored",
						zap.String("eventId", event.EventID),
					)
					_ = msg.Ack(false)
					continue
				}

				// ----------------------------
				// Process Event
				// ----------------------------

				switch event.EventType {

				case "order.create":

					data, err := json.Marshal(event.Payload)
					if err != nil {
						logger.Log.Error("Failed to marshal create payload", zap.Error(err))
						_ = msg.Nack(false, false)
						continue
					}

					var payload events.OrderCreatePayload

					if err := json.Unmarshal(data, &payload); err != nil {
						logger.Log.Error("Invalid create payload", zap.Error(err))
						_ = msg.Nack(false, false)
						continue
					}

					orderID, err := orderService.CreateOrder(payload)
					if err != nil {
						logger.Log.Error("Create order failed", zap.Error(err))
						_ = msg.Nack(false, true)
						continue
					}

					logger.Log.Info(
						"Order created",
						zap.String("orderId", orderID),
					)

				case "order.update.status":

					data, err := json.Marshal(event.Payload)
					if err != nil {
						logger.Log.Error("Failed to marshal status payload", zap.Error(err))
						_ = msg.Nack(false, false)
						continue
					}

					var payload events.OrderStatusUpdatePayload

					if err := json.Unmarshal(data, &payload); err != nil {
						logger.Log.Error("Invalid status payload", zap.Error(err))
						_ = msg.Nack(false, false)
						continue
					}

					if err := orderService.UpdateStatus(payload); err != nil {

						logger.Log.Error("Status update failed", zap.Error(err))

						// Don't retry invalid business events
						if err.Error() == "invalid status transition" {
							_ = msg.Ack(false)
						} else {
							_ = msg.Nack(false, true)
						}

						continue
					}

				case "order.update.items":

					data, err := json.Marshal(event.Payload)
					if err != nil {
						logger.Log.Error("Failed to marshal items payload", zap.Error(err))
						_ = msg.Nack(false, false)
						continue
					}

					var payload events.OrderItemsUpdatePayload

					if err := json.Unmarshal(data, &payload); err != nil {
						logger.Log.Error("Invalid items payload", zap.Error(err))
						_ = msg.Nack(false, false)
						continue
					}

					if err := orderService.UpdateItems(payload); err != nil {
						logger.Log.Error("Items update failed", zap.Error(err))
						_ = msg.Nack(false, true)
						continue
					}

				default:

					logger.Log.Warn(
						"Unknown event type",
						zap.String("type", event.EventType),
					)

					_ = msg.Nack(false, false)
					continue
				}

				// ----------------------------
				// Mark Event Processed
				// ----------------------------

				if err := processedRepo.MarkProcessed(event.EventID, event.EventType); err != nil {
					logger.Log.Error("Failed to mark processed event", zap.Error(err))
					_ = msg.Nack(false, true)
					continue
				}

				// ----------------------------
				// Acknowledge Message
				// ----------------------------

				if err := msg.Ack(false); err != nil {
					logger.Log.Error("Failed to acknowledge message", zap.Error(err))
				}
			}
		}
	}()

	return nil
}