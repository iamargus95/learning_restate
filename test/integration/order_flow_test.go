//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/iamargus95/learning_restate/internal/domain"
	"github.com/iamargus95/learning_restate/internal/eventing"
)

func TestCheckoutOverHTTP(t *testing.T) {
	orderID, sku := uniqueNames()
	seedInventory(t, sku, 10)

	var result domain.OrderResult
	postJSON(t, ingressURL()+"/OrderWorkflow/"+orderID+"/Run", domain.CreateOrderRequest{
		CustomerID: "integration-customer", SKU: sku, Quantity: 2, AmountCents: 2400,
	}, &result)
	if result.Status != domain.OrderStatusCompleted || result.OrderID != orderID {
		t.Fatalf("unexpected order result: %+v", result)
	}

	var inventory domain.InventorySnapshot
	postJSON(t, ingressURL()+"/Inventory/"+sku+"/Get", nil, &inventory)
	if inventory.Available != 8 || inventory.Reserved != 2 {
		t.Fatalf("unexpected inventory: %+v", inventory)
	}
}

func TestCheckoutFromKafkaEvent(t *testing.T) {
	orderID, sku := uniqueNames()
	seedInventory(t, sku, 5)

	event := domain.OrderSubmittedEvent{
		SpecVersion: "1.0",
		Type:        domain.OrderSubmittedEventType,
		Source:      "/integration-tests",
		ID:          "event-" + orderID,
		Time:        time.Now().UTC(),
		Subject:     orderID,
		Data: domain.CreateOrderRequest{
			CustomerID: "event-customer", SKU: sku, Quantity: 1, AmountCents: 500,
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := (eventing.Publisher{BaseURL: kafkaRESTURL()}).PublishJSON(
		ctx, "orders.submitted.v1", orderID, event,
	); err != nil {
		t.Fatalf("publish event: %v", err)
	}

	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		var receipt *domain.OrderEventReceipt
		postJSON(t, ingressURL()+"/OrderEvents/"+orderID+"/Get", nil, &receipt)
		if receipt != nil {
			if receipt.EventID != event.ID || receipt.Result.Status != domain.OrderStatusCompleted {
				t.Fatalf("unexpected event receipt: %+v", receipt)
			}
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
	t.Fatal("timed out waiting for Kafka event to reach OrderEvents")
}

func seedInventory(t *testing.T, sku string, quantity int) {
	t.Helper()
	var snapshot domain.InventorySnapshot
	postJSON(t, ingressURL()+"/Inventory/"+sku+"/Seed", domain.SeedInventoryRequest{Quantity: quantity}, &snapshot)
}

func postJSON(t *testing.T, endpoint string, input, output any) {
	t.Helper()
	var body io.Reader
	if input != nil {
		encoded, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, body)
	if err != nil {
		t.Fatalf("create POST %s: %v", endpoint, err)
	}
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST %s: %v", endpoint, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		responseBody, _ := io.ReadAll(resp.Body)
		t.Fatalf("POST %s returned %s: %s", endpoint, resp.Status, responseBody)
	}
	if output != nil {
		if err := json.NewDecoder(resp.Body).Decode(output); err != nil {
			t.Fatalf("decode %s response: %v", endpoint, err)
		}
	}
}

func uniqueNames() (string, string) {
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	return "order-" + suffix, "sku-" + suffix
}

func ingressURL() string {
	return envOrDefault("RESTATE_INGRESS_URL", "http://localhost:8080")
}

func kafkaRESTURL() string {
	return envOrDefault("KAFKA_REST_URL", "http://localhost:18082")
}

func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
