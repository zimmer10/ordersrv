package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/zimmer10/ordersrv/internal/cache"
	"github.com/zimmer10/ordersrv/internal/db"
	"github.com/zimmer10/ordersrv/internal/model"
)

// --- Мок репозитория ---

type mockRepo struct {
	getOrder    func(ctx context.Context, id string) (*model.Order, error)
	loadRecent  func(ctx context.Context, limit int) ([]*model.Order, error)
	upsertOrder func(ctx context.Context, o *model.Order) error
}

func (m *mockRepo) GetOrder(ctx context.Context, id string) (*model.Order, error) {
	if m.getOrder != nil {
		return m.getOrder(ctx, id)
	}
	return nil, errors.New("not implemented")
}
func (m *mockRepo) LoadRecentOrders(ctx context.Context, limit int) ([]*model.Order, error) {
	if m.loadRecent != nil {
		return m.loadRecent(ctx, limit)
	}
	return nil, errors.New("not implemented")
}
func (m *mockRepo) UpsertOrder(ctx context.Context, o *model.Order) error {
	if m.upsertOrder != nil {
		return m.upsertOrder(ctx, o)
	}
	return nil
}

// --- ТЕСТЫ ---

func TestHealthCheck_OK(t *testing.T) {
	mr := &mockRepo{
		loadRecent: func(ctx context.Context, limit int) ([]*model.Order, error) {
			return nil, nil // имитируем доступность БД
		},
	}
	h := NewHandler(mr, cache.New())

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rr := httptest.NewRecorder()

	h.HealthCheck(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var resp HealthResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if resp.Status != "ok" || resp.DB != "ok" {
		t.Fatalf("unexpected health response: %+v", resp)
	}
}

func TestHealthCheck_DBDown(t *testing.T) {
	mr := &mockRepo{
		loadRecent: func(ctx context.Context, limit int) ([]*model.Order, error) {
			return nil, errors.New("db down")
		},
	}
	h := NewHandler(mr, cache.New())

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rr := httptest.NewRecorder()

	h.HealthCheck(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rr.Code)
	}
}

func TestGetOrder_CacheHit(t *testing.T) {
	c := cache.New()
	o := &model.Order{OrderUID: "id-1", TrackNumber: "TN-1"}
	c.Set(o)

	mr := &mockRepo{} // не должен вызываться
	h := NewHandler(mr, c)

	req := httptest.NewRequest(http.MethodGet, "/order/id-1", nil)
	rr := httptest.NewRecorder()

	h.GetOrder(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var got model.Order
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if got.OrderUID != "id-1" {
		t.Fatalf("unexpected order: %+v", got)
	}
}

func TestGetOrder_DBHit(t *testing.T) {
	c := cache.New()
	mr := &mockRepo{
		getOrder: func(ctx context.Context, id string) (*model.Order, error) {
			// имитируем небольшую работу
			time.Sleep(5 * time.Millisecond)
			return &model.Order{OrderUID: id, TrackNumber: "TN-2"}, nil
		},
	}
	h := NewHandler(mr, c)

	req := httptest.NewRequest(http.MethodGet, "/order/id-2", nil)
	rr := httptest.NewRecorder()

	h.GetOrder(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var got model.Order
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if got.OrderUID != "id-2" || got.TrackNumber != "TN-2" {
		t.Fatalf("unexpected order: %+v", got)
	}

	// второй запрос должен уже быть из кэша
	rr2 := httptest.NewRecorder()
	h.GetOrder(rr2, req)
	if rr2.Code != http.StatusOK {
		t.Fatalf("expected 200 on second request, got %d", rr2.Code)
	}
}

func TestGetOrder_NotFound(t *testing.T) {
	c := cache.New()
	mr := &mockRepo{
		getOrder: func(ctx context.Context, id string) (*model.Order, error) {
			return nil, &db.OrderNotFoundError{OrderUID: id}
		},
	}
	h := NewHandler(mr, c)

	req := httptest.NewRequest(http.MethodGet, "/order/unknown", nil)
	rr := httptest.NewRecorder()

	h.GetOrder(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
}
