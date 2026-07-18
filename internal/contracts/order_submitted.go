package contracts

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/iamargus95/learning_restate/internal/domain"
)

// DecodeOrderSubmitted performs strict decoding at the event boundary. Unknown
// fields fail fast, which prevents silent producer/consumer contract drift.
func DecodeOrderSubmitted(r io.Reader) (domain.OrderSubmittedEvent, error) {
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()

	var event domain.OrderSubmittedEvent
	if err := decoder.Decode(&event); err != nil {
		return domain.OrderSubmittedEvent{}, fmt.Errorf("decode order-submitted event: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return domain.OrderSubmittedEvent{}, errors.New("decode order-submitted event: expected one JSON object")
	}
	if err := ValidateOrderSubmitted(event); err != nil {
		return domain.OrderSubmittedEvent{}, err
	}
	return event, nil
}

func ValidateOrderSubmitted(event domain.OrderSubmittedEvent) error {
	if event.SpecVersion != "1.0" {
		return fmt.Errorf("specversion must be 1.0")
	}
	if event.Type != domain.OrderSubmittedEventType {
		return fmt.Errorf("type must be %q", domain.OrderSubmittedEventType)
	}
	if event.ID == "" {
		return errors.New("id is required")
	}
	if !strings.HasPrefix(event.Source, "/") {
		return errors.New("source must be a non-empty URI path beginning with /")
	}
	if event.Time.IsZero() {
		return errors.New("time is required")
	}
	if event.Subject == "" {
		return errors.New("subject is required and must contain the order ID")
	}
	if err := ValidateCreateOrder(event.Data); err != nil {
		return fmt.Errorf("data: %w", err)
	}
	return nil
}

func ValidateCreateOrder(req domain.CreateOrderRequest) error {
	if req.CustomerID == "" {
		return errors.New("customerId is required")
	}
	if req.SKU == "" {
		return errors.New("sku is required")
	}
	if req.Quantity <= 0 {
		return errors.New("quantity must be positive")
	}
	if req.AmountCents <= 0 {
		return errors.New("amountCents must be positive")
	}
	return nil
}
