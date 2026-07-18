package eventing

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Publisher sends raw Kafka keys and JSON values through Redpanda's Kafka REST
// proxy. It deliberately uses only the standard library to keep the local mock
// replaceable with a real Confluent/Kafka producer in production.
type Publisher struct {
	BaseURL string
	Client  *http.Client
}

func (p Publisher) PublishJSON(ctx context.Context, topic, key string, value any) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	requestBody := struct {
		Records []struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		} `json:"records"`
	}{Records: []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}{{
		Key:   base64.StdEncoding.EncodeToString([]byte(key)),
		Value: base64.StdEncoding.EncodeToString(payload),
	}}}

	body, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("marshal Kafka REST request: %w", err)
	}
	endpoint := strings.TrimRight(p.BaseURL, "/") + "/topics/" + url.PathEscape(topic)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create Kafka REST request: %w", err)
	}
	req.Header.Set("Content-Type", "application/vnd.kafka.binary.v2+json")
	req.Header.Set("Accept", "application/vnd.kafka.v2+json")

	client := p.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("publish to Kafka REST proxy: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("publish to Kafka REST proxy: status %s: %s", resp.Status, strings.TrimSpace(string(responseBody)))
	}
	return nil
}
