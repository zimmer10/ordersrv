package kafka

import (
	"context"
	"fmt"
	"log"

	"github.com/zimmer10/ordersrv/internal/cache"
	"github.com/zimmer10/ordersrv/internal/db"
	"github.com/zimmer10/ordersrv/internal/model"
)

type MessageHandler struct {
	repo  db.Repository
	cache *cache.Store
}

func NewHandler(repo db.Repository, cache *cache.Store) *MessageHandler {
	return &MessageHandler{repo: repo, cache: cache}
}

// валидация → upsert в БД → обновление кэша
func (h *MessageHandler) HandleOrder(ctx context.Context, order *model.Order) error {
	if err := order.ValidateAndNormalize(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	if err := h.repo.UpsertOrder(ctx, order); err != nil {
		return fmt.Errorf("db upsert failed: %w", err)
	}

	h.cache.Set(order)
	log.Printf("kafka: cached order uid=%s", order.OrderUID)
	return nil
}
