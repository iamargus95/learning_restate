package eventing

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestPublisherUsesRawKafkaKeyAndJSONValue(t *testing.T) {
	t.Parallel()

	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if got := r.URL.Path; got != "/topics/orders.submitted.v1" {
			t.Errorf("path = %q", got)
		}
		if got := r.Header.Get("Content-Type"); got != "application/vnd.kafka.binary.v2+json" {
			t.Errorf("content type = %q", got)
		}
		var body struct {
			Records []struct{ Key, Value string } `json:"records"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		key, _ := base64.StdEncoding.DecodeString(body.Records[0].Key)
		value, _ := base64.StdEncoding.DecodeString(body.Records[0].Value)
		if string(key) != "order-1" || string(value) != `{"answer":42}` {
			t.Errorf("decoded record = key %q value %q", key, value)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{"offsets":[{"partition":0,"offset":1}]}`)),
			Request:    r,
		}, nil
	})}

	err := (Publisher{BaseURL: "http://kafka-rest.test", Client: client}).PublishJSON(
		context.Background(), "orders.submitted.v1", "order-1", map[string]int{"answer": 42},
	)
	if err != nil {
		t.Fatalf("PublishJSON() error = %v", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}
