package tryiton

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"reflect"
	"testing"
	"time"
)

// testdata/webhook-cases.json is a generated copy: edit
// tryiton/backend/api-contract/webhook-cases.json and run
// `node tryiton-sdk/sync-contract.mjs`.
type webhookFixture struct {
	ErrorName string        `json:"errorName"`
	Cases     []webhookCase `json:"cases"`
}

type webhookCase struct {
	Name    string            `json:"name"`
	Secret  string            `json:"secret"`
	Headers map[string]string `json:"headers"`
	Payload string            `json:"payload"`
	Now     int64             `json:"now"`
	Expect  string            `json:"expect"`
	Event   interface{}       `json:"event"`
}

func loadWebhookFixture(t *testing.T) webhookFixture {
	t.Helper()
	data, err := os.ReadFile("testdata/webhook-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture webhookFixture
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func webhookHeader(headers map[string]string) http.Header {
	h := http.Header{}
	for name, value := range headers {
		h.Set(name, value)
	}
	return h
}

func TestVerifyWebhookContract(t *testing.T) {
	fixture := loadWebhookFixture(t)
	if WebhookVerificationFailed != fixture.ErrorName {
		t.Fatalf("WebhookVerificationFailed = %q, fixture says %q", WebhookVerificationFailed, fixture.ErrorName)
	}

	for _, c := range fixture.Cases {
		c := c
		t.Run(c.Name, func(t *testing.T) {
			opts := VerifyWebhookOptions{Now: time.Unix(c.Now, 0)}
			event, err := VerifyWebhookWithOptions([]byte(c.Payload), webhookHeader(c.Headers), c.Secret, opts)

			if c.Expect == "event" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				encoded, _ := json.Marshal(event)
				var got interface{}
				if err := json.Unmarshal(encoded, &got); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, c.Event) {
					t.Fatalf("event = %v, want %v", got, c.Event)
				}
				return
			}

			var apiErr *Error
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %v, want *Error", err)
			}
			if apiErr.Name != fixture.ErrorName || apiErr.Status != 0 {
				t.Fatalf("error = %+v, want Name %q and Status 0", apiErr, fixture.ErrorName)
			}
		})
	}
}

func TestWebhookEventTryOnData(t *testing.T) {
	c := loadWebhookFixture(t).Cases[0]
	event, err := VerifyWebhookWithOptions([]byte(c.Payload), webhookHeader(c.Headers), c.Secret, VerifyWebhookOptions{Now: time.Unix(c.Now, 0)})
	if err != nil {
		t.Fatal(err)
	}
	data, err := event.TryOnData()
	if err != nil {
		t.Fatal(err)
	}
	if data.Status != "completed" || len(data.Output) != 1 || data.Error != nil || data.JobID == "" {
		t.Fatalf("data = %+v", data)
	}
}

func TestVerifyWebhookTolerance(t *testing.T) {
	c := loadWebhookFixture(t).Cases[0]
	opts := VerifyWebhookOptions{Now: time.Unix(c.Now+120, 0), Tolerance: time.Minute}
	if _, err := VerifyWebhookWithOptions([]byte(c.Payload), webhookHeader(c.Headers), c.Secret, opts); err == nil {
		t.Fatal("want an error outside the tolerance")
	}
}
