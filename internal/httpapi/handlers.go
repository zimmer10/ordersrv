package httpapi

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/zimmer10/ordersrv/internal/cache"
	"github.com/zimmer10/ordersrv/internal/db"
)

type Handler struct {
	repo  db.Repository
	cache *cache.Store
}

func NewHandler(repo db.Repository, cache *cache.Store) *Handler {
	return &Handler{
		repo:  repo,
		cache: cache,
	}
}

// HealthCheck возвращает состояние сервиса (доступность БД + статистика кэша).
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// берем одну запись для проверки бд
	_, err := h.repo.LoadRecentOrders(ctx, 1)

	stats := h.cache.Stats()
	resp := HealthResponse{
		Status: "ok",
		DB:     "ok",
		Cache:  fmt.Sprintf("size=%d, hits=%d, misses=%d", h.cache.Len(), stats.Hits, stats.Misses),
	}

	if err != nil {
		resp.Status = "degraded"
		resp.DB = "down"
		resp.Error = err.Error()
		JSON(w, http.StatusServiceUnavailable, resp)
		return
	}

	JSON(w, http.StatusOK, resp)
}

// GetOrder возвращает заказ по ID
func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// Извлекаем order_uid из URL.
	path := strings.TrimPrefix(r.URL.Path, "/order/")
	if path == "" {
		BadRequest(w, "order ID is required")
		return
	}
	orderUID := strings.Split(path, "/")[0]
	if orderUID == "" {
		BadRequest(w, "order ID is required")
		return
	}

	// пытаемся прочитать из кэша
	if order, found := h.cache.Get(orderUID); found {
		log.Printf("http: cache hit | order_id=%s | dur=%s", orderUID, time.Since(start))
		JSON(w, http.StatusOK, order)
		return
	}
	log.Printf("http: cache miss | order_id=%s | action=query_db", orderUID)

	// если нет в кэше — читаем из БД
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	order, err := h.repo.GetOrder(ctx, orderUID)
	if err != nil {
		if _, ok := err.(*db.OrderNotFoundError); ok {
			NotFound(w, fmt.Sprintf("order not found: %s", orderUID))
			return
		}
		InternalServerError(w, err)
		return
	}

	// кладём в кэш для последующих запросов
	h.cache.Set(order)
	log.Printf("http: db query ok | order_id=%s | dur=%s | cached=true", orderUID, time.Since(start))

	JSON(w, http.StatusOK, order)
}

func (h *Handler) ServeStatic(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/" {
		path = "/index.html"
	}

	basePath := "./web/static"
	filePath := filepath.Join(basePath, filepath.Clean(path))

	if !strings.HasPrefix(filepath.Clean(filePath), filepath.Clean(basePath)+string(filepath.Separator)) {
		NotFound(w, "file not found")
		return
	}

	http.ServeFile(w, r, filePath)
}

func (h *Handler) HomeRedirect(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" {
		http.ServeFile(w, r, "./web/static/index.html")
		return
	}
	NotFound(w, "page not found")
}
