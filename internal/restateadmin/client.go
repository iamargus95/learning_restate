package restateadmin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Client struct {
	BaseURL string
	HTTP    *http.Client
}

type Subscription struct {
	ID      string            `json:"id"`
	Source  string            `json:"source"`
	Sink    string            `json:"sink"`
	Options map[string]string `json:"options"`
}

func (c Client) RegisterDeployment(ctx context.Context, endpoint string) error {
	request := struct {
		URI   string `json:"uri"`
		Force bool   `json:"force"`
	}{URI: endpoint, Force: true}
	return c.doJSON(ctx, http.MethodPost, "/deployments", request, nil)
}

// EnsureSubscription makes the local bootstrap command safe to run repeatedly.
// Restate assigns subscription IDs, so source and sink form our natural key.
func (c Client) EnsureSubscription(ctx context.Context, source, sink string) (Subscription, bool, error) {
	var list struct {
		Subscriptions []Subscription `json:"subscriptions"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/subscriptions", nil, &list); err != nil {
		return Subscription{}, false, err
	}
	for _, subscription := range list.Subscriptions {
		if subscription.Source == source && subscription.Sink == sink {
			return subscription, false, nil
		}
	}

	request := struct {
		Source  string            `json:"source"`
		Sink    string            `json:"sink"`
		Options map[string]string `json:"options"`
	}{
		Source: source,
		Sink:   sink,
		Options: map[string]string{
			"auto.offset.reset": "earliest",
		},
	}
	var created Subscription
	if err := c.doJSON(ctx, http.MethodPost, "/subscriptions", request, &created); err != nil {
		return Subscription{}, false, err
	}
	return created, true, nil
}

func (c Client) doJSON(ctx context.Context, method, path string, requestBody, responseBody any) error {
	var body io.Reader
	if requestBody != nil {
		encoded, err := json.Marshal(requestBody)
		if err != nil {
			return fmt.Errorf("encode Restate Admin API request: %w", err)
		}
		body = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.BaseURL, "/")+path, body)
	if err != nil {
		return fmt.Errorf("create Restate Admin API request: %w", err)
	}
	if requestBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("call Restate Admin API: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		response, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
		return fmt.Errorf("Restate Admin API %s %s returned %s: %s", method, path, resp.Status, strings.TrimSpace(string(response)))
	}
	if responseBody != nil {
		if err := json.NewDecoder(resp.Body).Decode(responseBody); err != nil {
			return fmt.Errorf("decode Restate Admin API response: %w", err)
		}
	}
	return nil
}
