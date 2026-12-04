package tryiton

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// WebhookVerificationFailed is the Name of the *Error that VerifyWebhook
// returns when a request isn't a genuine TryItOn webhook.
const WebhookVerificationFailed = "WebhookVerificationFailed"

const (
	webhookSecretPrefix     = "whsec_"
	defaultWebhookTolerance = 5 * time.Minute
)

// WebhookEvent is a webhook event as VerifyWebhook returns it. Type is
// "tryon.completed", "tryon.failed" or "webhook.test". ID is the same on every
// retry: skip IDs you already handled.
type WebhookEvent struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	CreatedAt string          `json:"created_at"`
	Data      json.RawMessage `json:"data"`
}

// TryOnWebhookData is the Data of a tryon.completed or tryon.failed event:
// the job's status, as GetStatus returns it.
type TryOnWebhookData struct {
	JobID string `json:"jobId"`
	// Status is "completed" or "failed".
	Status string `json:"status"`
	// Output holds the result image URLs when completed. They expire after 72h.
	Output []string `json:"output"`
	// Error is why the job failed, as plain text, or nil.
	Error *string `json:"error"`
}

// TryOnData decodes Data of a tryon.completed or tryon.failed event.
func (e *WebhookEvent) TryOnData() (*TryOnWebhookData, error) {
	var data TryOnWebhookData
	if err := json.Unmarshal(e.Data, &data); err != nil {
		return nil, err
	}
	return &data, nil
}

// VerifyWebhookOptions tunes VerifyWebhookWithOptions. The zero value allows 5
// minutes of clock difference and uses the current time.
type VerifyWebhookOptions struct {
	// Tolerance is how far webhook-timestamp may be from Now.
	Tolerance time.Duration
	// Now is the current time. Set it in tests.
	Now time.Time
}

// VerifyWebhook checks that a webhook request came from TryItOn and returns its
// event. Pass the raw body exactly as it arrived: decoding the JSON and
// encoding it again changes the bytes and breaks the signature.
//
//	body, _ := io.ReadAll(r.Body)
//	event, err := tryiton.VerifyWebhook(body, r.Header, os.Getenv("TRYITON_WEBHOOK_SECRET"))
//
// It verifies the Standard Webhooks signature (webhook-id, webhook-timestamp,
// webhook-signature) with your whsec_ signing secret. During a secret rotation
// the request carries one signature per secret; any match passes. Otherwise it
// returns an *Error named WebhookVerificationFailed: answer with 400.
func VerifyWebhook(payload []byte, header http.Header, secret string) (*WebhookEvent, error) {
	return VerifyWebhookWithOptions(payload, header, secret, VerifyWebhookOptions{})
}

// VerifyWebhookWithOptions is VerifyWebhook with a custom tolerance or clock.
func VerifyWebhookWithOptions(payload []byte, header http.Header, secret string, opts VerifyWebhookOptions) (*WebhookEvent, error) {
	id := header.Get("webhook-id")
	timestamp := header.Get("webhook-timestamp")
	signatures := strings.Join(header.Values("webhook-signature"), " ")
	if id == "" || timestamp == "" || signatures == "" {
		return nil, webhookError("Missing webhook-id, webhook-timestamp or webhook-signature header.")
	}
	sent, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || sent < 0 || strings.TrimLeft(timestamp, "0123456789") != "" {
		return nil, webhookError("webhook-timestamp is not a Unix time in seconds.")
	}

	now, tolerance := opts.Now, opts.Tolerance
	if now.IsZero() {
		now = time.Now()
	}
	if tolerance <= 0 {
		tolerance = defaultWebhookTolerance
	}
	if age := now.Unix() - sent; age > int64(tolerance/time.Second) || -age > int64(tolerance/time.Second) {
		return nil, webhookError("webhook-timestamp is too far from the current time.")
	}

	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, webhookSecretPrefix))
	if err != nil || len(key) == 0 {
		return nil, webhookError("The signing secret is not a valid whsec_ secret.")
	}

	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + timestamp + "."))
	mac.Write(payload)
	expected := mac.Sum(nil)

	isSigned := false
	for _, entry := range strings.Split(signatures, " ") {
		version, signature, _ := strings.Cut(entry, ",")
		given, err := base64.StdEncoding.DecodeString(signature)
		// hmac.Equal compares in constant time.
		if version == "v1" && err == nil && hmac.Equal(given, expected) {
			isSigned = true
			break
		}
	}
	if !isSigned {
		return nil, webhookError("No webhook signature matches the signing secret.")
	}

	var event WebhookEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return nil, webhookError("The webhook body is not valid JSON.")
	}
	return &event, nil
}

func webhookError(message string) *Error {
	return &Error{Name: WebhookVerificationFailed, Message: message}
}
