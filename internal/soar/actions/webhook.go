package actions

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

var webhookClient = &http.Client{
	Timeout: 30 * time.Second,
	Transport: &http.Transport{
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	},
}

// WebhookAction sends a JSON POST to a configured URL.
//
// Required params:
//   - url  string   — destination URL (must be https in production)
//
// Optional params:
//   - payload map   — JSON body to send (defaults to empty object)
//   - secret  string — value appended as X-Webhook-Secret header (HMAC in a future iteration)
func WebhookAction(ctx context.Context, params map[string]interface{}) (string, error) {
	url, _ := params["url"].(string)
	if url == "" {
		return "", fmt.Errorf("notify:webhook — 'url' param is required")
	}

	payload := params["payload"]
	if payload == nil {
		payload = map[string]interface{}{"source": "gosiem"}
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshalling payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "GhostTech-GOSIEM/1.0")

	if secret, ok := params["secret"].(string); ok && secret != "" {
		req.Header.Set("X-Webhook-Secret", secret)
	}

	resp, err := webhookClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("sending webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("webhook returned %d", resp.StatusCode)
	}
	return fmt.Sprintf("webhook delivered to %s (status %d)", url, resp.StatusCode), nil
}

// LogAction records a message to the playbook run log without side effects.
func LogAction(_ context.Context, params map[string]interface{}) (string, error) {
	msg, _ := params["message"].(string)
	level, _ := params["level"].(string)
	if level == "" {
		level = "info"
	}
	return fmt.Sprintf("[%s] %s", level, msg), nil
}
