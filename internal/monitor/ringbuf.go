package monitor

import "sync"

type RingBuffer struct {
    mu       sync.RWMutex
    data     []Snapshot
    capacity int
    head     int
    size     int
}

func NewRingBuffer(capacity int) *RingBuffer {
    return &RingBuffer{data: make([]Snapshot, capacity), capacity: capacity}
}

func (rb *RingBuffer) Push(s Snapshot) {
    rb.mu.Lock()
    defer rb.mu.Unlock()
    rb.data[rb.head] = s
    rb.head = (rb.head + 1) % rb.capacity
    if rb.size < rb.capacity { rb.size++ }
}

func (rb *RingBuffer) All() []Snapshot {
    rb.mu.RLock()
    defer rb.mu.RUnlock()
    result := make([]Snapshot, rb.size)
    for i := 0; i < rb.size; i++ {
        idx := (rb.head - rb.size + i) % rb.capacity
        if idx < 0 { idx += rb.capacity }
        result[i] = rb.data[idx]
    }
    return result
}

func (rb *RingBuffer) Tail(n int) []Snapshot {
    rb.mu.RLock()
    defer rb.mu.RUnlock()
    if n > rb.size { n = rb.size }
    result := make([]Snapshot, n)
    for i := 0; i < n; i++ {
        idx := (rb.head - n + i) % rb.capacity
        if idx < 0 { idx += rb.capacity }
        result[i] = rb.data[idx]
    }
    return result
}
