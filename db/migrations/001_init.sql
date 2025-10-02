CREATE TABLE IF NOT EXISTS orders (
  order_uid TEXT PRIMARY KEY,
  track_number TEXT NOT NULL,
  entry TEXT NOT NULL,
  locale TEXT,
  internal_signature TEXT,
  customer_id TEXT NOT NULL,
  delivery_service TEXT,
  shardkey TEXT,
  sm_id INTEGER,
  date_created TIMESTAMPTZ NOT NULL,
  oof_shard TEXT
);

CREATE TABLE IF NOT EXISTS deliveries (
  order_uid TEXT PRIMARY KEY REFERENCES orders(order_uid) ON DELETE CASCADE,
  name TEXT NOT NULL,
  phone TEXT,
  zip TEXT,
  city TEXT,
  address TEXT,
  region TEXT,
  email TEXT
);

CREATE TABLE IF NOT EXISTS payments (
  order_uid TEXT PRIMARY KEY REFERENCES orders(order_uid) ON DELETE CASCADE,
  transaction TEXT NOT NULL,
  request_id TEXT,
  currency TEXT NOT NULL,
  provider TEXT NOT NULL,
  amount INTEGER NOT NULL,
  payment_dt BIGINT NOT NULL,
  bank TEXT,
  delivery_cost INTEGER NOT NULL,
  goods_total INTEGER NOT NULL,
  custom_fee INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS items (
  id BIGSERIAL PRIMARY KEY,
  order_uid TEXT NOT NULL REFERENCES orders(order_uid) ON DELETE CASCADE,
  chrt_id BIGINT NOT NULL,
  track_number TEXT NOT NULL,
  price INTEGER NOT NULL,
  rid TEXT NOT NULL,
  name TEXT NOT NULL,
  sale INTEGER NOT NULL,
  size TEXT,
  total_price INTEGER NOT NULL,
  nm_id BIGINT NOT NULL,
  brand TEXT,
  status INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS items_order_uid_idx ON items(order_uid);
CREATE INDEX IF NOT EXISTS orders_date_created_idx ON orders(date_created);
