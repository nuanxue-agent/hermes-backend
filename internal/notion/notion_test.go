package notion

import "testing"

func TestNewClient(t *testing.T) {
	c := NewClient("test-key-123", "kotlin-page-id", "android-page-id")
	if c == nil {
		t.Fatal("expected client, got nil")
	}
	if c.apiKey != "test-key-123" {
		t.Errorf("apiKey = %q, want %q", c.apiKey, "test-key-123")
	}
}

func TestClientDocumentsEmptySection(t *testing.T) {
	c := NewClient("test-key", "", "")
	docs, err := c.Documents("kotlin")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(docs) != 0 {
		t.Errorf("expected 0 docs with empty section, got %d", len(docs))
	}
}

func TestClientDocumentNotFound(t *testing.T) {
	c := NewClient("test-key", "kp", "ap")
	_, err := c.Document("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent doc, got nil")
	}
}

func TestSectionID(t *testing.T) {
	c := NewClient("key", "kotlin-123", "android-456")
	if got := c.sectionID("kotlin"); got != "kotlin-123" {
		t.Errorf("kotlin section = %q, want %q", got, "kotlin-123")
	}
	if got := c.sectionID("android"); got != "android-456" {
		t.Errorf("android section = %q, want %q", got, "android-456")
	}
	if got := c.sectionID("unknown"); got != "" {
		t.Errorf("unknown section = %q, want empty", got)
	}
}

func TestDocumentStruct(t *testing.T) {
	d := Document{
		ID:      "abc-123",
		Title:   "Kotlin — July 13, 2026 — 09:00 WIB",
		Content: "## Hot Takes\n\n1. **Test**",
		Created: "2026-07-13T09:00:00Z",
		URL:     "https://notion.so/abc123",
	}
	if d.ID == "" || d.Title == "" || d.Content == "" {
		t.Error("document fields should not be empty")
	}
}
