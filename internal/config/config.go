package config

import (
	"fmt"
	"log"
	"os"
	"strings"
	"strconv"

	_ "github.com/joho/godotenv/autoload" // автоподгрузка .env при старте
)

type Config struct {
	Addr    string   // HTTP bind address, напр. ":8081"
	Brokers []string // список Kafka брокеров
	Topic   string   // Kafka topic
	Group   string   // Kafka consumer group
	PGDSN   string   // строка подключения к Postgres
	CacheWarmLimit int     // количество заказов для прогрева кэша
}

func Load() (*Config, error) {
	cfg := &Config{
		Addr:    getEnv("APP_HTTP_ADDR", ":8081"),
		Brokers: splitAndTrim(getEnv("KAFKA_BROKERS", "")),
		Topic:   getEnv("KAFKA_TOPIC", ""),
		Group:   getEnv("KAFKA_GROUP", ""),
		PGDSN:   getEnv("PG_URL", ""), // используем PG_URL из .env
		CacheWarmLimit: getEnvInt("CACHE_WARM_LIMIT", 1000), // по умолчанию 1000 зака
		
	}

	// Валидация обязательных полей
	if len(cfg.Brokers) == 0 {
		return nil, fmt.Errorf("KAFKA_BROKERS is required")
	}
	if cfg.Topic == "" {
		return nil, fmt.Errorf("KAFKA_TOPIC is required")
	}
	if cfg.Group == "" {
		return nil, fmt.Errorf("KAFKA_GROUP is required")
	}
	if cfg.PGDSN == "" {
		return nil, fmt.Errorf("PG_URL is required")
	}

	log.Printf("config loaded: addr=%s, brokers=%v, topic=%s, group=%s",
		cfg.Addr, cfg.Brokers, cfg.Topic, cfg.Group)

	return cfg, nil
}

// Вспомогательная функция для получения целочисленных переменных окружения
func getEnvInt(key string, defaultValue int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
		log.Printf("invalid value for %s, using default: %d", key, defaultValue)
	}
	return defaultValue
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func splitAndTrim(v string) []string {
	if v == "" {
		return nil
	}
	parts := strings.Split(v, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}
