package fcm

import "testing"

func TestNewClient(t *testing.T) {
	c, err := NewClient("cred.json", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c == nil {
		t.Fatal("expected client, got nil")
	}
	if c.serverKey != "" {
		t.Error("serverKey should be empty when file missing")
	}
}

func TestClientWithServerKey(t *testing.T) {
	c, err := NewClient("", "AAAA-test-key")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.serverKey != "AAAA-test-key" {
		t.Errorf("serverKey = %q, want %q", c.serverKey, "AAAA-test-key")
	}
}

func TestNotificationStruct(t *testing.T) {
	n := Notification{
		Title: "Kotlin Daily Ready",
		Body:  "24 new items curated",
		Data: map[string]string{
			"type":    "curation",
			"section": "kotlin",
			"url":     "https://notion.so/abc123",
		},
	}
	if n.Title == "" || n.Body == "" || len(n.Data) == 0 {
		t.Error("notification fields should not be empty")
	}
}

func TestCronResultStruct(t *testing.T) {
	cr := CronResult{
		Section: "kotlin",
		URL:     "https://notion.so/abc123",
		Status:  "ok",
		Items:   24,
	}
	if cr.Section == "" || cr.URL == "" || cr.Status == "" {
		t.Error("cron result fields should not be empty")
	}
}
