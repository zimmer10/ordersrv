# ordersrv — сервис заказов (Go + PostgreSQL + Kafka + Cache)

Мини-сервис на Go, который читает заказы из **Kafka**, валидирует и сохраняет их в **PostgreSQL**, кэширует последние заказы в памяти и отдаёт их по **HTTP**. В составе репозитория — простая HTML-страница для запроса заказа по `order_uid`.

---

## Установка и запуск

### 1) Переменные окружения
Скопируйте пример и при необходимости измените значения:

```bash
cp .env.example .env
```
Ключевые переменные `.env` (для запуска сервиса на хосте):

```ini
APP_HTTP_ADDR=:8081
PG_URL=postgres://app:app@localhost:5432/ordersrv?sslmode=disable
KAFKA_BROKERS=localhost:9094
KAFKA_TOPIC=orders
KAFKA_GROUP=ordersrv
CACHE_WARM_LIMIT=1000
```

> Если продьюсер или сервис работают **внутри docker-сети** `ordersrv_default`, используйте брокер `ordersrv-kafka:9092`.

### 2) Инфраструктура (Docker)

Поднимите Postgres и Kafka, примените миграции и сиды:
```bash
make up
make migrate
make seed
make status      # SELECT count(*) FROM orders;
```
Полезные логи:
```bash
make logs-db
make logs-kafka
```

### 3) Запуск сервиса
```bash
go run ./cmd/ordersrv
```
Проверка доступности:
```bash
curl -i http://localhost:8081/healthz
```
Откройте в браузере `http://localhost:8081/` и введите `order_uid`.

---

## Проверка работы

### Отправка тестового сообщения в Kafka

Скрипт продьюсера использует образ `edenhill/kcat` через Docker.

**(внутри docker-сети):**
```bash
KAFKA_NETWORK=ordersrv_default BROKER=ordersrv-kafka:9092 ./scripts/produce_example.sh b563feb7b2b84b6test
```
После отправки проверьте:
```bash
curl -s http://localhost:8081/order/b563feb7b2b84b6test | jq .
```

### HTTP API

#### `GET /healthz`
Пример ответа:
```json
{
  "status": "ok",
  "db": "ok",
  "cache": "size=2, hits=10, misses=3"
}
```
Коды ответов:
- `200 OK` — всё в порядке.
- `503 Service Unavailable` — деградация (например, нет соединения с БД).

#### `GET /order/{order_uid}`
Возвращает заказ (из кэша или БД).  
Коды ответов:
- `200 OK` — найден.
- `404 Not Found` — не найден.
- `500 Internal Server Error` — внутренняя ошибка.

---

### Проверка, что кэш ускоряет повторные чтения

Идея простая: первый запрос к заказу читает из БД (дольше), второй — из кэша (быстрее).

#### Вариант без прогрева кэша 

1) Остановите сервис (если запущен) и стартуйте его без прогрева:
```bash
CACHE_WARM_LIMIT=0 go run ./cmd/ordersrv
```

2) В другом терминале выполните два запроса к одному и тому же order_id
```bash
ORDER_ID=b563feb7b2b84b6test

curl -s -o /dev/null -w "cold:  %{time_total}s\n"  http://localhost:8081/order/$ORDER_ID
curl -s -o /dev/null -w "warm:  %{time_total}s\n"  http://localhost:8081/order/$ORDER_ID
```
3) Посмотрите сводку /healthz (увидите рост hits/misses)
```bash
curl -s http://localhost:8081/healthz
```
---

### Завершение работы:

- `Ctrl+C` → обработка сигнала → остановка consumer → `server.Shutdown()` → закрытие соединений с БД.

---

## Траблшутинг

- **Kafka: `connection refused`**
  - С хоста подключайтесь к `localhost:9094`.
  - Из контейнера/сети `ordersrv_default` — к `ordersrv-kafka:9092`.

- **`/healthz` возвращает `degraded`**
  - Проверьте Postgres: `make logs-db`, `make psql`, корректность `PG_URL`.

- **`GET /order/{id}` → 404**
  - Отправьте сообщение в Kafka или выполните `make seed`.

---


