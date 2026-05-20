package auditsink

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"lazuli.dev/runtime/lazuli/audit"
)

func TestSplunkSinkShip(t *testing.T) {
	var got map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/services/collector" {
			t.Fatalf("path = %q, want /services/collector", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Splunk test-token" {
			t.Fatalf("missing Splunk auth header")
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	sink := &SplunkSink{URL: server.URL, Token: "test-token", Client: server.Client()}
	err := sink.Ship(context.Background(), audit.Row{
		ID:         7,
		Command:    "user.disable",
		Actor:      "admin:1",
		Decision:   "denied",
		Fields:     map[string]any{"reason": "policy"},
		RecordedAt: time.Unix(1700000000, 0).UTC(),
	})
	if err != nil {
		t.Fatalf("Ship returned error: %v", err)
	}
	event := got["event"].(map[string]any)
	if event["command"] != "user.disable" || event["decision"] != "denied" {
		t.Fatalf("unexpected event: %#v", event)
	}
}
