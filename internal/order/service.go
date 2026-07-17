package order

import (
	"fmt"

	"github.com/iamargus95/learning_restate/internal/domain"
	restate "github.com/restatedev/sdk-go"
)

const resultKey = "result"

type OrderWorkflow struct{}

func (OrderWorkflow) Run(ctx restate.WorkflowContext, req domain.CreateOrderRequest) (domain.OrderResult, error) {
	orderID := restate.Key(ctx)
	result := domain.OrderResult{OrderID: orderID, Status: domain.OrderStatusPending}
	restate.Set(ctx, resultKey, result)

	if err := validateCreateOrder(req); err != nil {
		return domain.OrderResult{}, restate.TerminalErrorf("invalid order: %v", err)
	}

	reservation, err := restate.Object[domain.Reservation](
		ctx, "Inventory", req.SKU, "Reserve",
	).Request(domain.ReserveInventoryRequest{Quantity: req.Quantity})
	if err != nil {
		return domain.OrderResult{}, err
	}
	result.ReservationID = reservation.ID
	restate.Set(ctx, resultKey, result)

	receipt, err := restate.Object[domain.PaymentReceipt](
		ctx, "Payment", orderID, "Charge",
	).Request(domain.ChargePaymentRequest{
		CustomerID:  req.CustomerID,
		AmountCents: req.AmountCents,
	})
	if err != nil {
		_, releaseErr := restate.Object[bool](
			ctx, "Inventory", req.SKU, "Release",
		).Request(domain.ReleaseInventoryRequest{ReservationID: reservation.ID})
		if releaseErr != nil {
			return domain.OrderResult{}, releaseErr
		}

		result.Status = domain.OrderStatusCancelled
		result.Message = fmt.Sprintf("payment failed: %v", err)
		restate.Set(ctx, resultKey, result)
		return result, nil
	}

	result.Status = domain.OrderStatusCompleted
	result.PaymentID = receipt.PaymentID
	result.Message = "checkout completed"
	restate.Set(ctx, resultKey, result)

	restate.ServiceSend(ctx, "Notification", "Send").Send(domain.NotificationRequest{
		CustomerID: req.CustomerID,
		OrderID:    orderID,
		Message:    "Your order is confirmed.",
	})
	return result, nil
}

func validateCreateOrder(req domain.CreateOrderRequest) error {
	if req.CustomerID == "" {
		return fmt.Errorf("customerId is required")
	}
	if req.SKU == "" {
		return fmt.Errorf("sku is required")
	}
	if req.Quantity <= 0 {
		return fmt.Errorf("quantity must be positive")
	}
	if req.AmountCents <= 0 {
		return fmt.Errorf("amountCents must be positive")
	}
	return nil
}

func (OrderWorkflow) Status(ctx restate.WorkflowSharedContext) (*domain.OrderResult, error) {
	return restate.Get[*domain.OrderResult](ctx, resultKey)
}

type Notification struct{}

func (Notification) Send(ctx restate.Context, req domain.NotificationRequest) error {
	_, err := restate.Run(ctx, func(ctx restate.RunContext) (restate.Void, error) {
		// Replace this with SES, SNS, or another notification provider.
		fmt.Printf("notified customer %s about order %s: %s\n", req.CustomerID, req.OrderID, req.Message)
		return restate.Void{}, nil
	}, restate.WithName("send-order-notification"))
	return err
}
