package model

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

type Delivery struct {
	Name    string `json:"name" db:"name"`
	Phone   string `json:"phone" db:"phone"`
	Zip     string `json:"zip" db:"zip"`
	City    string `json:"city" db:"city"`
	Address string `json:"address" db:"address"`
	Region  string `json:"region" db:"region"`
	Email   string `json:"email" db:"email"`
}

type Payment struct {
	Transaction  string `json:"transaction" db:"transaction"`
	RequestID    string `json:"request_id" db:"request_id"`
	Currency     string `json:"currency" db:"currency"`
	Provider     string `json:"provider" db:"provider"`
	Amount       int    `json:"amount" db:"amount"`
	PaymentDT    int64  `json:"payment_dt" db:"payment_dt"`
	Bank         string `json:"bank" db:"bank"`
	DeliveryCost int    `json:"delivery_cost" db:"delivery_cost"`
	GoodsTotal   int    `json:"goods_total" db:"goods_total"`
	CustomFee    int    `json:"custom_fee" db:"custom_fee"`
}

type Item struct {
	ChrtID      int64  `json:"chrt_id" db:"chrt_id"`
	TrackNumber string `json:"track_number" db:"track_number"`
	Price       int    `json:"price" db:"price"`
	RID         string `json:"rid" db:"rid"`
	Name        string `json:"name" db:"name"`
	Sale        int    `json:"sale" db:"sale"`
	Size        string `json:"size" db:"size"`
	TotalPrice  int    `json:"total_price" db:"total_price"`
	NmID        int64  `json:"nm_id" db:"nm_id"`
	Brand       string `json:"brand" db:"brand"`
	Status      int    `json:"status" db:"status"`
}

type Order struct {
	OrderUID        string    `json:"order_uid" db:"order_uid"`
	TrackNumber     string    `json:"track_number" db:"track_number"`
	Entry           string    `json:"entry" db:"entry"`
	Delivery        Delivery  `json:"delivery" db:"-"`
	Payment         Payment   `json:"payment" db:"-"`
	Items           []Item    `json:"items" db:"-"`
	Locale          string    `json:"locale" db:"locale"`
	InternalSign    string    `json:"internal_signature" db:"internal_signature"`
	CustomerID      string    `json:"customer_id" db:"customer_id"`
	DeliveryService string    `json:"delivery_service" db:"delivery_service"`
	ShardKey        string    `json:"shardkey" db:"shardkey"`
	SmID            int       `json:"sm_id" db:"sm_id"`
	DateCreatedRaw  string    `json:"date_created" db:"-"`
	DateCreated     time.Time `json:"-" db:"date_created"`
	OofShard        string    `json:"oof_shard" db:"oof_shard"`
}

// выполняет валидацию полей и нормализует значения
func (o *Order) ValidateAndNormalize() error {
	var errors []string

	if o.OrderUID == "" {
		errors = append(errors, "order_uid is required")
	} else if utf8.RuneCountInString(o.OrderUID) < 3 {
		errors = append(errors, "order_uid must be at least 3 characters long")
	}
	if o.TrackNumber == "" {
		errors = append(errors, "track_number is required")
	}
	if o.Entry == "" {
		errors = append(errors, "entry is required")
	}
	if o.CustomerID == "" {
		errors = append(errors, "customer_id is required")
	}

	if o.DateCreatedRaw == "" {
		errors = append(errors, "date_created is required")
	} else {
		parsedTime, err := time.Parse(time.RFC3339, o.DateCreatedRaw)
		if err != nil {
			errors = append(errors, fmt.Sprintf("date_created has invalid format: %v", err))
		} else {
			o.DateCreated = parsedTime.UTC()
		}
	}

	// Delivery
	if o.Delivery.Name == "" {
		errors = append(errors, "delivery.name is required")
	}
	if o.Delivery.Phone != "" && !isValidPhone(o.Delivery.Phone) {
		errors = append(errors, "delivery.phone has invalid format")
	}
	if o.Delivery.Email != "" && !isValidEmail(o.Delivery.Email) {
		errors = append(errors, "delivery.email has invalid format")
	}

	// Payment
	if o.Payment.Transaction == "" {
		errors = append(errors, "payment.transaction is required")
	} else if o.Payment.Transaction != o.OrderUID {
		errors = append(errors, "payment.transaction must match order_uid")
	}
	if o.Payment.Currency == "" {
		errors = append(errors, "payment.currency is required")
	}
	if o.Payment.Provider == "" {
		errors = append(errors, "payment.provider is required")
	}
	if o.Payment.Amount < 0 {
		errors = append(errors, "payment.amount cannot be negative")
	}
	if o.Payment.PaymentDT <= 0 {
		errors = append(errors, "payment.payment_dt must be positive")
	}

	// Items
	if len(o.Items) == 0 {
		errors = append(errors, "at least one item is required")
	}
	for i, item := range o.Items {
		if item.ChrtID <= 0 {
			errors = append(errors, fmt.Sprintf("items[%d].chrt_id must be positive", i))
		}
		if item.TrackNumber == "" {
			errors = append(errors, fmt.Sprintf("items[%d].track_number is required", i))
		}
		if item.Price < 0 {
			errors = append(errors, fmt.Sprintf("items[%d].price cannot be negative", i))
		}
		if item.TotalPrice < 0 {
			errors = append(errors, fmt.Sprintf("items[%d].total_price cannot be negative", i))
		}
		if item.Name == "" {
			errors = append(errors, fmt.Sprintf("items[%d].name is required", i))
		}
		if item.Sale < 0 || item.Sale > 100 {
			errors = append(errors, fmt.Sprintf("items[%d].sale must be between 0 and 100", i))
		}
	}

	// нормализация строк
	o.OrderUID = strings.TrimSpace(o.OrderUID)
	o.TrackNumber = strings.TrimSpace(o.TrackNumber)
	o.Entry = strings.TrimSpace(o.Entry)
	o.Locale = strings.TrimSpace(o.Locale)
	o.CustomerID = strings.TrimSpace(o.CustomerID)
	o.DeliveryService = strings.TrimSpace(o.DeliveryService)

	o.Delivery.Name = strings.TrimSpace(o.Delivery.Name)
	o.Delivery.Phone = strings.TrimSpace(o.Delivery.Phone)
	o.Delivery.Email = strings.TrimSpace(o.Delivery.Email)
	o.Delivery.City = strings.TrimSpace(o.Delivery.City)
	o.Delivery.Address = strings.TrimSpace(o.Delivery.Address)

	o.Payment.Transaction = strings.TrimSpace(o.Payment.Transaction)
	o.Payment.Currency = strings.TrimSpace(strings.ToUpper(o.Payment.Currency))

	if len(errors) > 0 {
		return fmt.Errorf("validation failed: %s", strings.Join(errors, "; "))
	}
	return nil
}

// простая проверка наличия '@' и точки
func isValidEmail(email string) bool {
	return strings.Contains(email, "@") && strings.Contains(email, ".")
}

// базовая проверка допустимых символов и минимальной длины
func isValidPhone(phone string) bool {
	for _, r := range phone {
		if !(r >= '0' && r <= '9') && r != '+' && r != '-' && r != ' ' && r != '(' && r != ')' {
			return false
		}
	}
	return len(phone) >= 5
}
