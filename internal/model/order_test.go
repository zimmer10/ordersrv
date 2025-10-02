package model


import (
	"strings"
	"testing"
)

func TestValidateAndNormalize_Valid(t *testing.T) {
	o := &Order{
		OrderUID:       "b563feb7b2b84b6test",
		TrackNumber:    "WBILMTESTTRACK",
		Entry:          "WBIL",
		CustomerID:     "test",
		DateCreatedRaw: "2021-11-26T06:22:19Z",
		Delivery: Delivery{
			Name:  "Test Testov",
			Phone: "+9720000000",
			Email: "test@gmail.com",
		},
		Payment: Payment{
			Transaction: "b563feb7b2b84b6test",
			Currency:    "USD",
			Provider:    "wbpay",
			Amount:      1817,
			PaymentDT:   1637907727,
		},
		Items: []Item{
			{ChrtID: 1, TrackNumber: "WBILMTESTTRACK", Price: 1, TotalPrice: 1, Name: "X"},
		},
	}

	if err := o.ValidateAndNormalize(); err != nil {
		t.Fatalf("expected valid order, got error: %v", err)
	}
	if o.DateCreated.IsZero() {
		t.Fatalf("expected DateCreated parsed to time, got zero")
	}
}

func TestValidateAndNormalize_Invalid(t *testing.T) {
	o := &Order{
		OrderUID:       "ab", // короткий
		TrackNumber:    "",
		Entry:          "",
		CustomerID:     "",
		DateCreatedRaw: "bad-time",
		Delivery: Delivery{
			Email: "not-an-email",
			Name:  "",
		},
		Payment: Payment{
			Transaction: "",
			Currency:    "",
			Provider:    "",
			Amount:      -1,
			PaymentDT:   0,
		},
		Items: []Item{},
	}

	err := o.ValidateAndNormalize()
	if err == nil {
		t.Fatalf("expected error for invalid order, got nil")
	}
	msg := err.Error()
	for _, substr := range []string{
		"order_uid must be at least 3",
		"track_number is required",
		"entry is required",
		"customer_id is required",
		"date_created has invalid format",
		"delivery.name is required",
		"delivery.email has invalid format",
		"payment.transaction is required",
		"payment.currency is required",
		"payment.provider is required",
		"payment.amount cannot be negative",
		"payment.payment_dt must be positive",
		"at least one item is required",
	} {
		if !strings.Contains(msg, substr) {
			t.Errorf("expected error to contain %q, got: %s", substr, msg)
		}
	}
}
