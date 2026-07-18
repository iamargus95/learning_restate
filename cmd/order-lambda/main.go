package main

import (
	"log"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/iamargus95/learning_restate/internal/order"
	"github.com/iamargus95/learning_restate/internal/orderevents"
	restate "github.com/restatedev/sdk-go"
	"github.com/restatedev/sdk-go/server"
)

func main() {
	handler, err := server.NewRestate().
		Bind(restate.Reflect(order.OrderWorkflow{})).
		Bind(restate.Reflect(order.Notification{})).
		Bind(restate.Reflect(orderevents.OrderEvents{})).
		Bidirectional(false).
		LambdaHandler()
	if err != nil {
		log.Fatal(err)
	}
	lambda.Start(handler)
}
