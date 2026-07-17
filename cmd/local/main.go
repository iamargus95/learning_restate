package main

import (
	"context"
	"log"

	"github.com/iamargus95/learning_restate/internal/inventory"
	"github.com/iamargus95/learning_restate/internal/order"
	"github.com/iamargus95/learning_restate/internal/payment"
	restate "github.com/restatedev/sdk-go"
	"github.com/restatedev/sdk-go/server"
)

func main() {
	err := server.NewRestate().
		Bind(restate.Reflect(inventory.Inventory{})).
		Bind(restate.Reflect(payment.Payment{})).
		Bind(restate.Reflect(order.OrderWorkflow{})).
		Bind(restate.Reflect(order.Notification{})).
		Start(context.Background(), ":9080")
	if err != nil {
		log.Fatal(err)
	}
}
