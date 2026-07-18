package contracts

import (
	"strings"
	"testing"
	"time"

	"github.com/iamargus95/learning_restate/internal/domain"
)

func TestDecodeOrderSubmitted(t *testing.T) {
	t.Parallel()

	const payload = `{
      "specversion":"1.0",
      "type":"com.example.checkout.order-submitted.v1",
      "source":"/examples/storefront",
      "id":"event-1001",
      "time":"2026-07-18T10:00:00Z",
      "subject":"order-1001",
      "data":{"customerId":"customer-42","sku":"coffee-beans","quantity":2,"amountCents":2400}
    }`

	event, err := DecodeOrderSubmitted(strings.NewReader(payload))
	if err != nil {
		t.Fatalf("DecodeOrderSubmitted() error = %v", err)
	}
	if event.Subject != "order-1001" || event.Data.Quantity != 2 {
		t.Fatalf("unexpected event: %+v", event)
	}
}

func TestDecodeOrderSubmittedRejectsContractDrift(t *testing.T) {
	t.Parallel()

	const payload = `{"specversion":"1.0","type":"com.example.checkout.order-submitted.v1","source":"/test","id":"event-1","time":"2026-07-18T10:00:00Z","subject":"order-1","unexpected":true,"data":{"customerId":"c","sku":"s","quantity":1,"amountCents":1}}`
	if _, err := DecodeOrderSubmitted(strings.NewReader(payload)); err == nil {
		t.Fatal("expected unknown field to fail strict contract decoding")
	}
}

func TestValidateOrderSubmitted(t *testing.T) {
	t.Parallel()

	valid := domain.OrderSubmittedEvent{
		SpecVersion: "1.0",
		Type:        domain.OrderSubmittedEventType,
		Source:      "/tests",
		ID:          "event-1",
		Time:        time.Now(),
		Subject:     "order-1",
		Data: domain.CreateOrderRequest{
			CustomerID: "customer-1", SKU: "sku-1", Quantity: 1, AmountCents: 100,
		},
	}

	tests := []struct {
		name   string
		mutate func(*domain.OrderSubmittedEvent)
	}{
		{name: "wrong version", mutate: func(e *domain.OrderSubmittedEvent) { e.SpecVersion = "2.0" }},
		{name: "wrong type", mutate: func(e *domain.OrderSubmittedEvent) { e.Type = "other" }},
		{name: "missing id", mutate: func(e *domain.OrderSubmittedEvent) { e.ID = "" }},
		{name: "bad source", mutate: func(e *domain.OrderSubmittedEvent) { e.Source = "tests" }},
		{name: "missing time", mutate: func(e *domain.OrderSubmittedEvent) { e.Time = time.Time{} }},
		{name: "missing subject", mutate: func(e *domain.OrderSubmittedEvent) { e.Subject = "" }},
		{name: "bad data", mutate: func(e *domain.OrderSubmittedEvent) { e.Data.Quantity = 0 }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := valid
			tt.mutate(&event)
			if err := ValidateOrderSubmitted(event); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
