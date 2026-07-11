package ws

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"nhooyr.io/websocket"
)

type Message struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

type Hub struct {
	mu      sync.RWMutex
	clients map[*websocket.Conn]context.CancelFunc
}

func NewHub() *Hub {
	return &Hub{clients: make(map[*websocket.Conn]context.CancelFunc)}
}

func (h *Hub) Handle(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		log.Printf("websocket accept failed: %v", err)
		return
	}
	ctx, cancel := context.WithCancel(r.Context())

	h.mu.Lock()
	h.clients[conn] = cancel
	h.mu.Unlock()

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				conn.Ping(ctx)
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		for {
			_, _, err := conn.Read(ctx)
			if err != nil {
				break
			}
		}
		cancel()
		h.mu.Lock()
		delete(h.clients, conn)
		h.mu.Unlock()
		conn.Close(websocket.StatusNormalClosure, "")
	}()
}

func (h *Hub) Broadcast(msg Message) {
	data, _ := json.Marshal(msg)

	h.mu.RLock()
	defer h.mu.RUnlock()

	for conn := range h.clients {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		w, err := conn.Writer(ctx, websocket.MessageText)
		if err != nil {
			cancel()
			continue
		}
		w.Write(data)
		w.Close()
		cancel()
	}
}
