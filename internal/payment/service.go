package payment

import (
	"fmt"

	"github.com/iamargus95/learning_restate/internal/domain"
	restate "github.com/restatedev/sdk-go"
)

const receiptKey = "receipt"

type Payment struct{}

func (Payment) Charge(ctx restate.ObjectContext, req domain.ChargePaymentRequest) (domain.PaymentReceipt, error) {
	existing, err := restate.Get[*domain.PaymentReceipt](ctx, receiptKey)
	if err != nil {
		return domain.PaymentReceipt{}, err
	}
	if existing != nil {
		return *existing, nil
	}
	if req.CustomerID == "" {
		return domain.PaymentReceipt{}, restate.TerminalErrorf("customerId is required")
	}
	if req.AmountCents <= 0 {
		return domain.PaymentReceipt{}, restate.TerminalErrorf("amountCents must be positive")
	}

	receipt := domain.PaymentReceipt{
		PaymentID:   restate.UUID(ctx).String(),
		OrderID:     restate.Key(ctx),
		AmountCents: req.AmountCents,
	}
	receipt, err = restate.Run(ctx, func(ctx restate.RunContext) (domain.PaymentReceipt, error) {
		// Replace this with a payment provider call. Restate journals the result,
		// so a replay does not execute a successful charge twice.
		fmt.Printf("charged customer %s for %d cents\n", req.CustomerID, req.AmountCents)
		return receipt, nil
	}, restate.WithName("charge-payment-provider"))
	if err != nil {
		return domain.PaymentReceipt{}, err
	}

	restate.Set(ctx, receiptKey, receipt)
	return receipt, nil
}

func (Payment) Refund(ctx restate.ObjectContext) (domain.PaymentReceipt, error) {
	receipt, err := restate.Get[*domain.PaymentReceipt](ctx, receiptKey)
	if err != nil {
		return domain.PaymentReceipt{}, err
	}
	if receipt == nil {
		return domain.PaymentReceipt{}, restate.TerminalErrorf("order %s has no payment", restate.Key(ctx))
	}
	if receipt.Refunded {
		return *receipt, nil
	}

	_, err = restate.Run(ctx, func(ctx restate.RunContext) (restate.Void, error) {
		fmt.Printf("refunded payment %s\n", receipt.PaymentID)
		return restate.Void{}, nil
	}, restate.WithName("refund-payment-provider"))
	if err != nil {
		return domain.PaymentReceipt{}, err
	}

	receipt.Refunded = true
	restate.Set(ctx, receiptKey, *receipt)
	return *receipt, nil
}

func (Payment) Get(ctx restate.ObjectSharedContext) (*domain.PaymentReceipt, error) {
	return restate.Get[*domain.PaymentReceipt](ctx, receiptKey)
}
