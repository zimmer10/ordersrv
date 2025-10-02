package kafka

import (
	"encoding/json"
	"testing"

	"github.com/zimmer10/ordersrv/internal/model"
)

func TestProcessor_ProcessMessage_Valid(t *testing.T) {
	p := NewProcessor()
	in := model.Order{
		OrderUID:    "ok-1",
		TrackNumber: "TN1",
	}
	raw, _ := json.Marshal(in)

	out, err := p.ProcessMessage(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.OrderUID != "ok-1" || out.TrackNumber != "TN1" {
		t.Fatalf("unexpected parsed object: %+v", out)
	}
}

func TestProcessor_ProcessMessage_BadJSON(t *testing.T) {
	p := NewProcessor()
	if _, err := p.ProcessMessage([]byte("{oops")); err == nil {
		t.Fatalf("expected error for bad json")
	}
}

func TestProcessor_ProcessMessage_MissingFields(t *testing.T) {
	p := NewProcessor()

	// без order_uid
	raw1 := []byte(`{"track_number":"TN"}`)
	if _, err := p.ProcessMessage(raw1); err == nil {
		t.Fatalf("expected error for missing order_uid")
	}

	// без track_number
	raw2 := []byte(`{"order_uid":"x"}`)
	if _, err := p.ProcessMessage(raw2); err == nil {
		t.Fatalf("expected error for missing track_number")
	}
}
