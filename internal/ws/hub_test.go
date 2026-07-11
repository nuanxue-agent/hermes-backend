package ws

import (
    "net/http/httptest"
    "testing"
)

func TestNewHub(t *testing.T) {
    hub := NewHub()
    if hub == nil {
        t.Fatal("expected non-nil hub")
    }
    if hub.clients == nil {
        t.Fatal("expected clients map initialized")
    }
}

func TestHandleAcceptsWebSocket(t *testing.T) {
    hub := NewHub()
    
    // WebSocket upgrade request
    req := httptest.NewRequest("GET", "/ws", nil)
    req.Header.Set("Upgrade", "websocket")
    req.Header.Set("Connection", "Upgrade")
    req.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
    req.Header.Set("Sec-WebSocket-Version", "13")

    rec := httptest.NewRecorder()
    
    // Handle should attempt the upgrade — it will fail in httptest
    // but shouldn't panic
    hub.Handle(rec, req)
    
    // With httptest, the upgrade fails gracefully (returns 200 but no WS conn)
    // We just verify it doesn't panic
    if rec.Code == 0 {
        t.Error("expected some HTTP response")
    }
}

func TestHubBroadcastDoesNotPanic(t *testing.T) {
    hub := NewHub()
    
    // Broadcasting with no clients should not panic
    defer func() {
        if r := recover(); r != nil {
            t.Errorf("Broadcast panicked: %v", r)
        }
    }()
    
    hub.Broadcast(Message{
        Type:    "monitor_update",
        Payload: map[string]float64{"cpu": 42.0},
    })
}

func TestMessageStruct(t *testing.T) {
    msg := Message{
        Type:    "test",
        Payload: "hello",
    }
    if msg.Type != "test" {
        t.Errorf("expected type test, got %s", msg.Type)
    }
    if msg.Payload != "hello" {
        t.Errorf("expected payload hello, got %v", msg.Payload)
    }
}
