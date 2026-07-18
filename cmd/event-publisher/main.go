package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/iamargus95/learning_restate/internal/contracts"
	"github.com/iamargus95/learning_restate/internal/eventing"
)

func main() {
	file := flag.String("file", "contracts/examples/order-submitted-v1.json", "order-submitted JSON file")
	topic := flag.String("topic", "orders.submitted.v1", "Kafka topic")
	brokerURL := flag.String("kafka-rest-url", envOrDefault("KAFKA_REST_URL", "http://localhost:18082"), "Kafka REST proxy URL")
	flag.Parse()

	f, err := os.Open(*file)
	if err != nil {
		log.Fatalf("open event: %v", err)
	}
	defer f.Close()

	event, err := contracts.DecodeOrderSubmitted(f)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := (eventing.Publisher{BaseURL: *brokerURL}).PublishJSON(ctx, *topic, event.Subject, event); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("published %s to %s with Kafka key %s\n", event.ID, *topic, event.Subject)
}

func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
