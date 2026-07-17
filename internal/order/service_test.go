package order

import (
	"testing"

	"github.com/iamargus95/learning_restate/internal/domain"
)

func TestValidateCreateOrder(t *testing.T) {
	valid := domain.CreateOrderRequest{
		CustomerID:  "customer-42",
		SKU:         "coffee-beans",
		Quantity:    2,
		AmountCents: 2400,
	}

	tests := []struct {
		name    string
		mutate  func(*domain.CreateOrderRequest)
		wantErr bool
	}{
		{name: "valid", mutate: func(*domain.CreateOrderRequest) {}},
		{name: "missing customer", mutate: func(req *domain.CreateOrderRequest) { req.CustomerID = "" }, wantErr: true},
		{name: "missing sku", mutate: func(req *domain.CreateOrderRequest) { req.SKU = "" }, wantErr: true},
		{name: "zero quantity", mutate: func(req *domain.CreateOrderRequest) { req.Quantity = 0 }, wantErr: true},
		{name: "negative amount", mutate: func(req *domain.CreateOrderRequest) { req.AmountCents = -1 }, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := valid
			tt.mutate(&req)
			err := validateCreateOrder(req)
			if tt.wantErr && err == nil {
				t.Fatal("expected an error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
