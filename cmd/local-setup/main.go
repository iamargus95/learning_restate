package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/iamargus95/learning_restate/internal/restateadmin"
)

func main() {
	adminURL := flag.String("admin-url", "http://localhost:9070", "Restate Admin API URL")
	endpoint := flag.String("endpoint", "http://host.docker.internal:9080", "service endpoint reachable from the Restate container")
	source := flag.String("source", "kafka://local-kafka/orders.submitted.v1", "event subscription source")
	sink := flag.String("sink", "service://OrderEvents/OnOrderSubmitted", "event subscription sink")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client := restateadmin.Client{BaseURL: *adminURL}

	if err := retry(ctx, func() error { return client.RegisterDeployment(ctx, *endpoint) }); err != nil {
		log.Fatalf("register service deployment: %v", err)
	}
	fmt.Printf("discovered services at %s\n", *endpoint)

	subscription, created, err := client.EnsureSubscription(ctx, *source, *sink)
	if err != nil {
		log.Fatalf("configure Kafka subscription: %v", err)
	}
	if created {
		fmt.Printf("created subscription %s: %s -> %s\n", subscription.ID, subscription.Source, subscription.Sink)
		return
	}
	fmt.Printf("subscription %s already configured\n", subscription.ID)
}

func retry(ctx context.Context, operation func() error) error {
	var lastErr error
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		if err := operation(); err == nil {
			return nil
		} else {
			lastErr = err
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("timed out: %w", lastErr)
		case <-ticker.C:
		}
	}
}
