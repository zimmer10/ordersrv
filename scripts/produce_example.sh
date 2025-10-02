#!/usr/bin/env bash
set -euo pipefail

# Использование:
#   ./scripts/produce_example.sh                # дефолтный order_uid
#   ./scripts/produce_example.sh my-order-123   # свой order_uid
#
# Переменные окружения:
#   TOPIC=orders
#   BROKER=localhost:9094             # внешний listener (по умолчанию, с хоста)
#   # или внутри docker-сети:
#   # BROKER=ordersrv-kafka:9092
#   # KAFKA_NETWORK=ordersrv_default

ORDER_UID="${1:-b563feb7b2b84b6test}"
TOPIC="${TOPIC:-orders}"
BROKER="${BROKER:-localhost:9094}"

# Формируем JSON без "read -d ''"
PAYLOAD="$(cat <<'JSON'
{
  "order_uid": "__ORDER_UID__",
  "track_number": "WBILMTESTTRACK",
  "entry": "WBIL",
  "delivery": {
    "name": "Test Testov",
    "phone": "+9720000000",
    "zip": "2639809",
    "city": "Kiryat Mozkin",
    "address": "Ploshad Mira 15",
    "region": "Kraiot",
    "email": "test@gmail.com"
  },
  "payment": {
    "transaction": "__ORDER_UID__",
    "request_id": "",
    "currency": "USD",
    "provider": "wbpay",
    "amount": 1817,
    "payment_dt": 1637907727,
    "bank": "alpha",
    "delivery_cost": 1500,
    "goods_total": 317,
    "custom_fee": 0
  },
  "items": [
    {
      "chrt_id": 9934930,
      "track_number": "WBILMTESTTRACK",
      "price": 453,
      "rid": "ab4219087a764ae0btest",
      "name": "Mascaras",
      "sale": 30,
      "size": "0",
      "total_price": 317,
      "nm_id": 2389212,
      "brand": "Vivienne Sabo",
      "status": 202
    }
  ],
  "locale": "en",
  "internal_signature": "",
  "customer_id": "test",
  "delivery_service": "meest",
  "shardkey": "9",
  "sm_id": 99,
  "date_created": "2021-11-26T06:22:19Z",
  "oof_shard": "1"
}
JSON
)"

# Подставим ORDER_UID в JSON
PAYLOAD="${PAYLOAD//__ORDER_UID__/${ORDER_UID}}"

# Сжать в одну строку, чтобы kcat не резал по \n
PAYLOAD_ONELINE="$(printf '%s' "$PAYLOAD" | tr -d '\n')"

# Если брокер внутри docker-сети — добавим --network
DOCKER_NET_ARGS=()
if [[ "${BROKER}" == "ordersrv-kafka:9092" || -n "${KAFKA_NETWORK:-}" ]]; then
  DOCKER_NET_ARGS=(--network "${KAFKA_NETWORK:-ordersrv_default}")
fi

echo "→ Producing to ${BROKER} topic=${TOPIC} key=${ORDER_UID}"
printf '%s' "$PAYLOAD_ONELINE" | docker run --rm -i "${DOCKER_NET_ARGS[@]}" edenhill/kcat:1.7.1 \
  -P -b "${BROKER}" -t "${TOPIC}" -k "${ORDER_UID}"
echo "✓ Sent."

