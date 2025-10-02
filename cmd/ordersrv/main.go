package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zimmer10/ordersrv/internal/cache"
	"github.com/zimmer10/ordersrv/internal/config"
	"github.com/zimmer10/ordersrv/internal/db"
	"github.com/zimmer10/ordersrv/internal/httpapi"
	"github.com/zimmer10/ordersrv/internal/kafka"
)

func main() {
	// 1) конфиг
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: load failed: %v", err)
	}

	// 2) подключение к PG
	pg, err := db.New(context.Background(), cfg.PGDSN)
	if err != nil {
		log.Fatalf("postgres: connect failed: %v", err)
	}
	defer pg.Close()

	// 3) кэш + прогрев
	cacheStore := cache.New()
	log.Printf("cache: initialized")

	repo := db.NewRepo(pg)

	warmCtx, warmCancel := context.WithTimeout(context.Background(), 30*time.Second)
	{
		limit := cfg.CacheWarmLimit
		log.Printf("cache: warm start limit=%d", limit)
		if orders, err := repo.LoadRecentOrders(warmCtx, limit); err != nil {
			log.Printf("cache: warm failed: %v", err)
		} else {
			cacheStore.Warm(orders)
			log.Printf("cache: warm done count=%d", len(orders))
		}
	}
	warmCancel()

	// 4) HTTP сервер
	router := httpapi.NewRouter(repo, cacheStore)
	server := &http.Server{
		Addr:    cfg.Addr,
		Handler: router.Handler(),
	}

	// 5) контекст завершения по сигналу
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// 6) запуск HTTP
	go func() {
		log.Printf("http: listening on %s", cfg.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http: server error: %v", err)
		}
	}()

	// 7) kafka consumer
	proc := kafka.NewProcessor()
	handler := kafka.NewHandler(repo, cacheStore)
	consumer := kafka.NewConsumer(cfg.Brokers, cfg.Topic, cfg.Group, proc, handler)

	go func() {
		log.Printf("kafka: consumer starting (topic=%s, group=%s)", cfg.Topic, cfg.Group)
		if err := consumer.Run(ctx); err != nil {
			log.Printf("kafka: consumer stopped with error: %v", err)
		} else {
			log.Printf("kafka: consumer stopped")
		}
	}()

	// 8) ожидание завершения
	<-ctx.Done()
	log.Printf("shutdown: signal received, stopping services")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Run уже выйдет по ctx.Done(), Close — на всякий случай
	_ = consumer.Close()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("http: shutdown error: %v", err)
	}

	log.Printf("shutdown: complete; cache stats: %+v", cacheStore.Stats())
	os.Exit(0)
}
