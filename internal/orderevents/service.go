package orderevents

import (
	"github.com/iamargus95/learning_restate/internal/contracts"
	"github.com/iamargus95/learning_restate/internal/domain"
	restate "github.com/restatedev/sdk-go"
)

const receiptKey = "receipt"

// OrderEvents is a virtual object keyed by order ID. Kafka record keys are
// mapped to virtual-object keys by Restate, giving each order an independent,
// ordered queue while different orders can run concurrently.
type OrderEvents struct{}

func (OrderEvents) OnOrderSubmitted(ctx restate.ObjectContext, event domain.OrderSubmittedEvent) (domain.OrderEventReceipt, error) {
	if err := contracts.ValidateOrderSubmitted(event); err != nil {
		return domain.OrderEventReceipt{}, restate.TerminalErrorf("invalid order-submitted event: %v", err)
	}

	orderID := restate.Key(ctx)
	if event.Subject != orderID {
		return domain.OrderEventReceipt{}, restate.TerminalErrorf(
			"event subject %q does not match Kafka record key %q", event.Subject, orderID,
		)
	}

	// Processing is idempotent per order key. Kafka redelivery, or a producer
	// retry with a new event ID, returns the already-persisted receipt.
	existing, err := restate.Get[*domain.OrderEventReceipt](ctx, receiptKey)
	if err != nil {
		return domain.OrderEventReceipt{}, err
	}
	if existing != nil {
		return *existing, nil
	}

	result, err := restate.Workflow[domain.OrderResult](
		ctx, "OrderWorkflow", orderID, "Run",
	).Request(event.Data)
	if err != nil {
		return domain.OrderEventReceipt{}, err
	}

	receipt := domain.OrderEventReceipt{EventID: event.ID, OrderID: orderID, Result: result}
	restate.Set(ctx, receiptKey, receipt)
	return receipt, nil
}

func (OrderEvents) Get(ctx restate.ObjectSharedContext) (*domain.OrderEventReceipt, error) {
	return restate.Get[*domain.OrderEventReceipt](ctx, receiptKey)
}
