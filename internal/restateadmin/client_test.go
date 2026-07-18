package restateadmin

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestEnsureSubscriptionIsIdempotent(t *testing.T) {
	t.Parallel()

	posts := 0
	httpClient := &http.Client{Transport: adminRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.Method {
		case http.MethodGet:
			var body strings.Builder
			_ = json.NewEncoder(&body).Encode(map[string]any{"subscriptions": []Subscription{{
				ID: "sub-1", Source: "kafka://local/orders", Sink: "service://Orders/Handle",
			}}})
			return response(r, http.StatusOK, body.String()), nil
		case http.MethodPost:
			posts++
			return response(r, http.StatusCreated, "{}"), nil
		default:
			t.Fatalf("unexpected method %s", r.Method)
			return nil, nil
		}
	})}

	subscription, created, err := (Client{BaseURL: "http://restate-admin.test", HTTP: httpClient}).EnsureSubscription(
		context.Background(), "kafka://local/orders", "service://Orders/Handle",
	)
	if err != nil {
		t.Fatalf("EnsureSubscription() error = %v", err)
	}
	if created || posts != 0 || subscription.ID != "sub-1" {
		t.Fatalf("created=%v posts=%d subscription=%+v", created, posts, subscription)
	}
}

type adminRoundTripFunc func(*http.Request) (*http.Response, error)

func (f adminRoundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func response(request *http.Request, status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    request,
	}
}
