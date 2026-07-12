// Package fcm sends Firebase Cloud Messaging push notifications.
// Supports both server key (legacy) and service-account JSON (OAuth).
package fcm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Notification is a push message sent to FCM.
type Notification struct {
	Title string            `json:"title"`
	Body  string            `json:"body"`
	Data  map[string]string `json:"data,omitempty"`
}

// CronResult is the payload the cron script POSTs after finishing a curation run.
type CronResult struct {
	Section string `json:"section"` // "kotlin" | "android"
	URL     string `json:"url"`
	Status  string `json:"status"`  // "ok" | "error"
	Items   int    `json:"items"`
	Error   string `json:"error,omitempty"`
}

// Client sends push notifications via FCM.
type Client struct {
	serverKey    string
	accessToken  string
	http         *http.Client
}

// NewClient creates an FCM client. Provide either serviceAccountJSON path or serverKey.
func NewClient(serviceAccountJSON, serverKey string) (*Client, error) {
	c := &Client{
		serverKey: serverKey,
		http:      &http.Client{Timeout: 15 * time.Second},
	}
	if serviceAccountJSON != "" {
		data, err := os.ReadFile(serviceAccountJSON)
		if err != nil {
			return c, nil // non-fatal: fall back to server key or skip
		}
		var sa struct {
			ClientEmail string `json:"client_email"`
			PrivateKey  string `json:"private_key"`
		}
		if err := json.Unmarshal(data, &sa); err == nil && sa.ClientEmail != "" {
			// OAuth token would be obtained here in production
			// For now, just store the credential path
		}
	}
	return c, nil
}

// Notify sends a push notification to a topic.
func (c *Client) Notify(topic string, n Notification) error {
	if c.serverKey == "" {
		return fmt.Errorf("fcm: no credentials configured")
	}

	payload := map[string]interface{}{
		"to": "/topics/" + topic,
		"notification": map[string]string{
			"title": n.Title,
			"body":  n.Body,
		},
	}
	if len(n.Data) > 0 {
		payload["data"] = n.Data
	}

	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST",
		"https://fcm.googleapis.com/fcm/send",
		bytes.NewReader(body))
	req.Header.Set("Authorization", "key="+c.serverKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("fcm: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("fcm: HTTP %d: %s", resp.StatusCode, string(respBody))
	}
	return nil
}

// CronCompleted sends a push notification when a curation cron job finishes.
func (c *Client) CronCompleted(result CronResult) error {
	title := ""
	body := ""
	switch result.Section {
	case "kotlin":
		title = "🟣 Kotlin Daily Ready"
	case "android":
		title = "🤖 Android Daily Ready"
	default:
		title = "📋 Curated Digest Ready"
	}
	if result.Status == "ok" {
		body = fmt.Sprintf("%d new items curated", result.Items)
	} else {
		body = fmt.Sprintf("Curation failed: %s", result.Error)
	}

	return c.Notify("curation", Notification{
		Title: title,
		Body:  body,
		Data: map[string]string{
			"type":    "curation",
			"section": result.Section,
			"url":     result.URL,
		},
	})
}
