package auditsink

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	lazuli "lazuli.dev/runtime/lazuli"
	"lazuli.dev/runtime/lazuli/audit"
)

var ErrUnimplemented = errors.New("lazuli-plugin-audit-sink: vendor unimplemented")

type SplunkSink struct {
	URL    string
	Token  string
	Client *http.Client
}

func init() {
	lazuli.RegisterAdapter("@plugin/audit-sink", &SplunkSink{})
}

func NewSplunkSink(hecURL, token string) *SplunkSink {
	return &SplunkSink{URL: hecURL, Token: token}
}

func (s *SplunkSink) Ship(ctx context.Context, row audit.Row) error {
	if strings.TrimSpace(s.URL) == "" || strings.TrimSpace(s.Token) == "" {
		return audit.ErrSinkUnavailable
	}
	endpoint, err := splunkCollectorURL(s.URL)
	if err != nil {
		return err
	}
	body, err := json.Marshal(splunkEvent(row))
	if err != nil {
		return fmt.Errorf("lazuli-plugin-audit-sink: encode splunk event: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("lazuli-plugin-audit-sink: build splunk request: %w", err)
	}
	req.Header.Set("Authorization", "Splunk "+s.Token)
	req.Header.Set("Content-Type", "application/json")
	client := s.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", audit.ErrSinkUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return fmt.Errorf("%w: splunk hec returned %s", audit.ErrSinkRateLimited, resp.Status)
	}
	if resp.StatusCode >= 500 {
		return fmt.Errorf("%w: splunk hec returned %s", audit.ErrSinkUnavailable, resp.Status)
	}
	return fmt.Errorf("lazuli-plugin-audit-sink: splunk hec returned %s", resp.Status)
}

func (s *SplunkSink) Close() error { return nil }

type DatadogLogsSink struct{}
type ElasticSink struct{}
type S3AthenaSink struct{}

func (DatadogLogsSink) Ship(context.Context, audit.Row) error { return ErrUnimplemented }
func (DatadogLogsSink) Close() error                          { return nil }
func (ElasticSink) Ship(context.Context, audit.Row) error     { return ErrUnimplemented }
func (ElasticSink) Close() error                              { return nil }
func (S3AthenaSink) Ship(context.Context, audit.Row) error    { return ErrUnimplemented }
func (S3AthenaSink) Close() error                             { return nil }

func splunkCollectorURL(base string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", audit.ErrSinkUnavailable
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/services/collector"
	return u.String(), nil
}

func splunkEvent(row audit.Row) map[string]any {
	return map[string]any{
		"sourcetype": "lazuli:audit",
		"time":       float64(row.RecordedAt.UnixNano()) / float64(time.Second),
		"event": map[string]any{
			"id":          row.ID,
			"command":     row.Command,
			"actor":       row.Actor,
			"tenant":      row.Tenant,
			"decision":    row.Decision,
			"fields":      row.Fields,
			"recorded_at": row.RecordedAt.UTC().Format(time.RFC3339Nano),
		},
	}
}
