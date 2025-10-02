package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/zimmer10/ordersrv/internal/model"
)

type Repository interface {
	UpsertOrder(ctx context.Context, o *model.Order) error
	GetOrder(ctx context.Context, orderUID string) (*model.Order, error)
	LoadRecentOrders(ctx context.Context, limit int) ([]*model.Order, error)
}

type repo struct {
	pg *PG
}

func NewRepo(pg *PG) Repository {
	return &repo{pg: pg}
}

// GetOrder возвращает заказ по его order_uid вместе с доставкой, оплатой и товарами
func (r *repo) GetOrder(ctx context.Context, orderUID string) (*model.Order, error) {
	const query = `
		SELECT 
			o.order_uid, o.track_number, o.entry, o.locale, o.internal_signature,
			o.customer_id, o.delivery_service, o.shardkey, o.sm_id, o.date_created, o.oof_shard,
			d.name, d.phone, d.zip, d.city, d.address, d.region, d.email,
			p.transaction, p.request_id, p.currency, p.provider, p.amount, p.payment_dt,
			p.bank, p.delivery_cost, p.goods_total, p.custom_fee
		FROM orders o
		LEFT JOIN deliveries d ON o.order_uid = d.order_uid
		LEFT JOIN payments p   ON o.order_uid = p.order_uid
		WHERE o.order_uid = $1
	`

	var order model.Order
	var delivery model.Delivery
	var payment model.Payment

	err := r.pg.pool.QueryRow(ctx, query, orderUID).Scan(
		&order.OrderUID, &order.TrackNumber, &order.Entry, &order.Locale, &order.InternalSign,
		&order.CustomerID, &order.DeliveryService, &order.ShardKey, &order.SmID, &order.DateCreated, &order.OofShard,
		&delivery.Name, &delivery.Phone, &delivery.Zip, &delivery.City, &delivery.Address, &delivery.Region, &delivery.Email,
		&payment.Transaction, &payment.RequestID, &payment.Currency, &payment.Provider, &payment.Amount, &payment.PaymentDT,
		&payment.Bank, &payment.DeliveryCost, &payment.GoodsTotal, &payment.CustomFee,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, &OrderNotFoundError{OrderUID: orderUID}
		}
		return nil, fmt.Errorf("get order: %w", err)
	}

	order.Delivery = delivery
	order.Payment = payment

	// загружаем товары заказа
	const itemsQuery = `
		SELECT chrt_id, track_number, price, rid, name, sale, size, 
		       total_price, nm_id, brand, status
		FROM items 
		WHERE order_uid = $1 
		ORDER BY chrt_id
	`
	rows, err := r.pg.pool.Query(ctx, itemsQuery, orderUID)
	if err != nil {
		return nil, fmt.Errorf("get order items: %w", err)
	}
	defer rows.Close()

	var items []model.Item
	for rows.Next() {
		var it model.Item
		if err := rows.Scan(
			&it.ChrtID, &it.TrackNumber, &it.Price, &it.RID, &it.Name, &it.Sale, &it.Size,
			&it.TotalPrice, &it.NmID, &it.Brand, &it.Status,
		); err != nil {
			return nil, fmt.Errorf("scan item: %w", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate items: %w", err)
	}

	order.Items = items
	order.DateCreatedRaw = order.DateCreated.Format(time.RFC3339)
	return &order, nil
}

// LoadRecentOrders возвращает последние limit заказов с доставкой, оплатой и товарами
func (r *repo) LoadRecentOrders(ctx context.Context, limit int) ([]*model.Order, error) {
	const query = `
		SELECT 
			o.order_uid, o.track_number, o.entry, o.locale, o.internal_signature,
			o.customer_id, o.delivery_service, o.shardkey, o.sm_id, o.date_created, o.oof_shard,
			d.name, d.phone, d.zip, d.city, d.address, d.region, d.email,
			p.transaction, p.request_id, p.currency, p.provider, p.amount, p.payment_dt,
			p.bank, p.delivery_cost, p.goods_total, p.custom_fee
		FROM orders o
		LEFT JOIN deliveries d ON o.order_uid = d.order_uid
		LEFT JOIN payments p   ON o.order_uid = p.order_uid
		ORDER BY o.date_created DESC 
		LIMIT $1
	`
	rows, err := r.pg.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("get recent orders: %w", err)
	}
	defer rows.Close()

	var orders []*model.Order
	orderMap := make(map[string]*model.Order)

	for rows.Next() {
		var order model.Order
		var delivery model.Delivery
		var payment model.Payment

		if err := rows.Scan(
			&order.OrderUID, &order.TrackNumber, &order.Entry, &order.Locale, &order.InternalSign,
			&order.CustomerID, &order.DeliveryService, &order.ShardKey, &order.SmID, &order.DateCreated, &order.OofShard,
			&delivery.Name, &delivery.Phone, &delivery.Zip, &delivery.City, &delivery.Address, &delivery.Region, &delivery.Email,
			&payment.Transaction, &payment.RequestID, &payment.Currency, &payment.Provider, &payment.Amount, &payment.PaymentDT,
			&payment.Bank, &payment.DeliveryCost, &payment.GoodsTotal, &payment.CustomFee,
		); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}

		order.Delivery = delivery
		order.Payment = payment
		order.DateCreatedRaw = order.DateCreated.Format(time.RFC3339)

		orders = append(orders, &order)
		orderMap[order.OrderUID] = &order
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate orders: %w", err)
	}

	// догружаем товары одним запросом для всех заказов
	if len(orders) > 0 {
		orderUIDs := make([]string, 0, len(orders))
		for _, o := range orders {
			orderUIDs = append(orderUIDs, o.OrderUID)
		}

		const itemsQuery = `
			SELECT order_uid, chrt_id, track_number, price, rid, name, sale, size, 
			       total_price, nm_id, brand, status
			FROM items 
			WHERE order_uid = ANY($1) 
			ORDER BY order_uid, chrt_id
		`
		rows, err := r.pg.pool.Query(ctx, itemsQuery, orderUIDs)
		if err != nil {
			return nil, fmt.Errorf("get items for orders: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var it model.Item
			var uid string
			if err := rows.Scan(
				&uid, &it.ChrtID, &it.TrackNumber, &it.Price, &it.RID, &it.Name,
				&it.Sale, &it.Size, &it.TotalPrice, &it.NmID, &it.Brand, &it.Status,
			); err != nil {
				return nil, fmt.Errorf("scan item: %w", err)
			}
			if o, ok := orderMap[uid]; ok {
				o.Items = append(o.Items, it)
			}
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("iterate items: %w", err)
		}
	}

	return orders, nil
}

// UpsertOrder выполняет идемпотентную запись заказа в одной транзакции
func (r *repo) UpsertOrder(ctx context.Context, o *model.Order) error {
	tx, err := r.pg.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) // безопасный откат при любой ошибке

	// orders: upsert
	const ordersQuery = `
		INSERT INTO orders (
			order_uid, track_number, entry, locale, internal_signature,
			customer_id, delivery_service, shardkey, sm_id, date_created, oof_shard
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (order_uid) DO UPDATE SET
			track_number = EXCLUDED.track_number,
			entry = EXCLUDED.entry,
			locale = EXCLUDED.locale,
			internal_signature = EXCLUDED.internal_signature,
			customer_id = EXCLUDED.customer_id,
			delivery_service = EXCLUDED.delivery_service,
			shardkey = EXCLUDED.shardkey,
			sm_id = EXCLUDED.sm_id,
			date_created = EXCLUDED.date_created,
			oof_shard = EXCLUDED.oof_shard
	`
	if _, err := tx.Exec(ctx, ordersQuery,
		o.OrderUID, o.TrackNumber, o.Entry, o.Locale, o.InternalSign,
		o.CustomerID, o.DeliveryService, o.ShardKey, o.SmID, o.DateCreated, o.OofShard,
	); err != nil {
		return fmt.Errorf("upsert orders: %w", err)
	}

	// deliveries: upsert
	const deliveriesQuery = `
		INSERT INTO deliveries (
			order_uid, name, phone, zip, city, address, region, email
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (order_uid) DO UPDATE SET
			name = EXCLUDED.name,
			phone = EXCLUDED.phone,
			zip = EXCLUDED.zip,
			city = EXCLUDED.city,
			address = EXCLUDED.address,
			region = EXCLUDED.region,
			email = EXCLUDED.email
	`
	if _, err := tx.Exec(ctx, deliveriesQuery,
		o.OrderUID, o.Delivery.Name, o.Delivery.Phone, o.Delivery.Zip,
		o.Delivery.City, o.Delivery.Address, o.Delivery.Region, o.Delivery.Email,
	); err != nil {
		return fmt.Errorf("upsert deliveries: %w", err)
	}

	// payments: upsert
	const paymentsQuery = `
		INSERT INTO payments (
			order_uid, transaction, request_id, currency, provider, amount,
			payment_dt, bank, delivery_cost, goods_total, custom_fee
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (order_uid) DO UPDATE SET
			transaction = EXCLUDED.transaction,
			request_id = EXCLUDED.request_id,
			currency = EXCLUDED.currency,
			provider = EXCLUDED.provider,
			amount = EXCLUDED.amount,
			payment_dt = EXCLUDED.payment_dt,
			bank = EXCLUDED.bank,
			delivery_cost = EXCLUDED.delivery_cost,
			goods_total = EXCLUDED.goods_total,
			custom_fee = EXCLUDED.custom_fee
	`
	if _, err := tx.Exec(ctx, paymentsQuery,
		o.OrderUID, o.Payment.Transaction, o.Payment.RequestID, o.Payment.Currency,
		o.Payment.Provider, o.Payment.Amount, o.Payment.PaymentDT, o.Payment.Bank,
		o.Payment.DeliveryCost, o.Payment.GoodsTotal, o.Payment.CustomFee,
	); err != nil {
		return fmt.Errorf("upsert payments: %w", err)
	}

	// items: полное пере-вставление (удаляем и вставляем актуальное)
	if _, err := tx.Exec(ctx, `DELETE FROM items WHERE order_uid = $1`, o.OrderUID); err != nil {
		return fmt.Errorf("delete items: %w", err)
	}

	if len(o.Items) > 0 {
		const itemsQuery = `
			INSERT INTO items (
				order_uid, chrt_id, track_number, price, rid, name, sale, size,
				total_price, nm_id, brand, status
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		`
		batch := &pgx.Batch{}
		for _, it := range o.Items {
			batch.Queue(itemsQuery,
				o.OrderUID, it.ChrtID, it.TrackNumber, it.Price, it.RID,
				it.Name, it.Sale, it.Size, it.TotalPrice, it.NmID,
				it.Brand, it.Status,
			)
		}
		br := tx.SendBatch(ctx, batch)
		for i := 0; i < batch.Len(); i++ {
			if _, err := br.Exec(); err != nil {
				br.Close()
				return fmt.Errorf("insert item %d: %w", i, err)
			}
		}
		if err := br.Close(); err != nil {
			return fmt.Errorf("close batch: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

type OrderNotFoundError struct {
	OrderUID string
}

func (e *OrderNotFoundError) Error() string {
	return fmt.Sprintf("order not found: %s", e.OrderUID)
}
