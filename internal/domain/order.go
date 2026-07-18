package domain

import "time"

const (
	OrderStatusPending   = "pending"
	OrderStatusCompleted = "completed"
	OrderStatusCancelled = "cancelled"
)

type CreateOrderRequest struct {
	CustomerID  string `json:"customerId"`
	SKU         string `json:"sku"`
	Quantity    int    `json:"quantity"`
	AmountCents int64  `json:"amountCents"`
}

type OrderResult struct {
	OrderID       string `json:"orderId"`
	Status        string `json:"status"`
	ReservationID string `json:"reservationId,omitempty"`
	PaymentID     string `json:"paymentId,omitempty"`
	Message       string `json:"message,omitempty"`
}

type SeedInventoryRequest struct {
	Quantity int `json:"quantity"`
}

type ReserveInventoryRequest struct {
	Quantity int `json:"quantity"`
}

type ReleaseInventoryRequest struct {
	ReservationID string `json:"reservationId"`
}

type InventorySnapshot struct {
	SKU       string `json:"sku"`
	Available int    `json:"available"`
	Reserved  int    `json:"reserved"`
}

type Reservation struct {
	ID       string `json:"id"`
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}

type ChargePaymentRequest struct {
	CustomerID  string `json:"customerId"`
	AmountCents int64  `json:"amountCents"`
}

type PaymentReceipt struct {
	PaymentID   string `json:"paymentId"`
	OrderID     string `json:"orderId"`
	AmountCents int64  `json:"amountCents"`
	Refunded    bool   `json:"refunded"`
}

type NotificationRequest struct {
	CustomerID string `json:"customerId"`
	OrderID    string `json:"orderId"`
	Message    string `json:"message"`
}

// OrderSubmittedEvent is the versioned contract accepted from Kafka. Its
// envelope follows the CloudEvents field naming convention while remaining a
// plain JSON message, so no CloudEvents library is required by learners.
type OrderSubmittedEvent struct {
	SpecVersion string             `json:"specversion"`
	Type        string             `json:"type"`
	Source      string             `json:"source"`
	ID          string             `json:"id"`
	Time        time.Time          `json:"time"`
	Subject     string             `json:"subject"`
	Data        CreateOrderRequest `json:"data"`
}

const OrderSubmittedEventType = "com.example.checkout.order-submitted.v1"

// OrderEventReceipt is persisted by the OrderEvents virtual object. It makes
// event processing observable without exposing Kafka consumer internals.
type OrderEventReceipt struct {
	EventID string      `json:"eventId"`
	OrderID string      `json:"orderId"`
	Result  OrderResult `json:"result"`
}
