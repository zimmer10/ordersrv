package kafka

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader    *kafka.Reader
	processor *Processor
	handler   *MessageHandler
}


func NewConsumer(brokers []string, topic, groupID string, processor *Processor, handler *MessageHandler) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		Topic:          topic,
		GroupID:        groupID,
		MinBytes:       10e3,            
		MaxBytes:       10e6,            
		MaxWait:        1 * time.Second, 
		StartOffset:    kafka.FirstOffset, // если у группы нет коммита — начнём с начала
		CommitInterval: 0,                 // коммитим вручную
	})

	return &Consumer{
		reader:    r,
		processor: processor,
		handler:   handler,
	}
}

// основной цикл обработки: FetchMessage → обработка → CommitMessages
func (c *Consumer) Run(ctx context.Context) error {
	cfg := c.reader.Config()
	log.Printf("kafka: consumer starting (topic=%s, group=%s)", cfg.Topic, cfg.GroupID)
	defer func() {
		if err := c.reader.Close(); err != nil {
			log.Printf("kafka: reader close error: %v", err)
		} else {
			log.Printf("kafka: reader closed")
		}
	}()

	for {
		// блокирующее ожидание следующего сообщения
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				log.Printf("kafka: context done, stopping consumer: %v", ctx.Err())
				return nil
			}
			return fmt.Errorf("kafka fetch: %w", err)
		}

		key := string(msg.Key)
		val := string(msg.Value)
		log.Printf("kafka: message received partition=%d offset=%d key=%q len=%d",
			msg.Partition, msg.Offset, key, len(val))

		// для отладки: печатаем первые N байт полезной нагрузки
		if l := len(val); l > 0 {
			const maxDump = 200
			dump := val
			if l > maxDump {
				dump = val[:maxDump] + "...(truncated)"
			}
			log.Printf("kafka: payload preview: %s", dump)
		}

		// парсинг JSON → Order
		order, perr := c.processor.ProcessMessage(msg.Value)
		if perr != nil {
			log.Printf("kafka: invalid json key=%q: %v", key, perr)

			// коммитим оффсет, чтобы пропустить сообщение и не зациклиться
			if err := c.reader.CommitMessages(ctx, msg); err != nil {
				log.Printf("kafka: commit failed after invalid json offset=%d: %v", msg.Offset, err)
			} else {
				log.Printf("kafka: offset committed=%d (skip: invalid json)", msg.Offset)
			}
			continue
		}

		// бизнес-обработка: валидация → сохранение в БД → обновление кэша.
		if err := c.handler.HandleOrder(ctx, order); err != nil {
			// временные ошибки (БД/сеть) — не коммитим, чтобы повторить позже
			if isTemporaryError(err) {
				log.Printf("kafka: temporary error at offset=%d: %v (will retry)", msg.Offset, err)
				time.Sleep(500 * time.Millisecond)
				continue
			}

			// постоянные ошибки (валидация/неисправимый кейс) — логируем и коммитим оффсет
			log.Printf("kafka: permanent error at offset=%d: %v (skip)", msg.Offset, err)
			if err := c.reader.CommitMessages(ctx, msg); err != nil {
				log.Printf("kafka: commit failed after permanent error offset=%d: %v", msg.Offset, err)
			} else {
				log.Printf("kafka: offset committed=%d (skip: permanent error)", msg.Offset)
			}
			continue
		}

		//  коммитим оффсет (at-least-once)
		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			log.Printf("kafka: commit failed offset=%d: %v", msg.Offset, err)
			// если коммит не удался — сообщение останется незафиксированным и будет переобработано позже
			continue
		}
		log.Printf("kafka: processed order_uid=%s; offset committed=%d", order.OrderUID, msg.Offset)
	}
}

func (c *Consumer) Close() error {
	if c.reader != nil {
		return c.reader.Close()
	}
	return nil
}

// для определения временных ошибок (БД/сеть/таймауты)
func isTemporaryError(err error) bool {
	if err == nil {
		return false
	}
	e := strings.ToLower(err.Error())
	return strings.Contains(e, "database") ||
		strings.Contains(e, "db") ||
		strings.Contains(e, "connect") ||
		strings.Contains(e, "connection") ||
		strings.Contains(e, "timeout") ||
		strings.Contains(e, "temporary") ||
		strings.Contains(e, "too many connections") ||
		strings.Contains(e, "deadlock") ||
		strings.Contains(e, "retry")
}
