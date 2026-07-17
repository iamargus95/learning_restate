package inventory

import (
	"github.com/iamargus95/learning_restate/internal/domain"
	restate "github.com/restatedev/sdk-go"
)

const (
	availableKey    = "available"
	reservationsKey = "reservations"
)

type Inventory struct{}

func (Inventory) Seed(ctx restate.ObjectContext, req domain.SeedInventoryRequest) (domain.InventorySnapshot, error) {
	if req.Quantity < 0 {
		return domain.InventorySnapshot{}, restate.TerminalErrorf("quantity must be non-negative")
	}

	restate.Set(ctx, availableKey, req.Quantity)
	restate.Set(ctx, reservationsKey, map[string]int{})
	return snapshot(ctx)
}

func (Inventory) Reserve(ctx restate.ObjectContext, req domain.ReserveInventoryRequest) (domain.Reservation, error) {
	if req.Quantity <= 0 {
		return domain.Reservation{}, restate.TerminalErrorf("quantity must be positive")
	}

	available, err := restate.Get[int](ctx, availableKey)
	if err != nil {
		return domain.Reservation{}, err
	}
	if available < req.Quantity {
		return domain.Reservation{}, restate.TerminalErrorf(
			"insufficient inventory for %s: requested %d, available %d",
			restate.Key(ctx), req.Quantity, available,
		)
	}

	reservation := domain.Reservation{
		ID:       restate.UUID(ctx).String(),
		SKU:      restate.Key(ctx),
		Quantity: req.Quantity,
	}
	reservations, err := restate.Get[map[string]int](ctx, reservationsKey)
	if err != nil {
		return domain.Reservation{}, err
	}
	if reservations == nil {
		reservations = make(map[string]int)
	}
	reservations[reservation.ID] = reservation.Quantity

	restate.Set(ctx, availableKey, available-req.Quantity)
	restate.Set(ctx, reservationsKey, reservations)
	return reservation, nil
}

func (Inventory) Release(ctx restate.ObjectContext, req domain.ReleaseInventoryRequest) (bool, error) {
	reservations, err := restate.Get[map[string]int](ctx, reservationsKey)
	if err != nil {
		return false, err
	}
	quantity, exists := reservations[req.ReservationID]
	if !exists {
		return false, nil
	}

	available, err := restate.Get[int](ctx, availableKey)
	if err != nil {
		return false, err
	}
	delete(reservations, req.ReservationID)
	restate.Set(ctx, availableKey, available+quantity)
	restate.Set(ctx, reservationsKey, reservations)
	return true, nil
}

func (Inventory) Get(ctx restate.ObjectSharedContext) (domain.InventorySnapshot, error) {
	return snapshot(ctx)
}

func snapshot(ctx restate.ObjectSharedContext) (domain.InventorySnapshot, error) {
	available, err := restate.Get[int](ctx, availableKey)
	if err != nil {
		return domain.InventorySnapshot{}, err
	}
	reservations, err := restate.Get[map[string]int](ctx, reservationsKey)
	if err != nil {
		return domain.InventorySnapshot{}, err
	}

	reserved := 0
	for _, quantity := range reservations {
		reserved += quantity
	}
	return domain.InventorySnapshot{
		SKU:       restate.Key(ctx),
		Available: available,
		Reserved:  reserved,
	}, nil
}
