package httpapi

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/zimmer10/ordersrv/internal/cache"
	"github.com/zimmer10/ordersrv/internal/db"
)

type Router struct {
	handler *Handler
}

func NewRouter(repo db.Repository, cache *cache.Store) *Router {
	return &Router{
		handler: NewHandler(repo, cache),
	}
}

func (r *Router) Handler() http.Handler {
	mux := http.NewServeMux()

	// маршруты
	mux.HandleFunc("/healthz", r.handler.HealthCheck)
	mux.HandleFunc("/order/", r.handler.GetOrder)
	mux.HandleFunc("/", r.handler.HomeRedirect)

	// оборачиваем в middleware: recovery → logging 
	return r.withLogging(r.withRecovery(mux))
}

// добавляет логирование запросов
func (r *Router) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		start := time.Now()

		// обертка для перехвата кода статуса
		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rw, req)

		duration := time.Since(start)
		log.Printf("http: %s %s -> %d (%v)", req.Method, req.URL.Path, rw.status, duration)
	})
}

// перехватывает паники и возвращает 500 вместо падения процесса
func (r *Router) withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("http: panic recovered: %v", err)
				InternalServerError(w, fmt.Errorf("internal server error"))
			}
		}()
		next.ServeHTTP(w, req)
	})
}

// обёртка над ResponseWriter для сохранения статуса ответа
type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}
