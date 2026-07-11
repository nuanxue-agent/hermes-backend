package logs

import (
    "bufio"
    "io"
    "os"
)

type RingBuffer struct {
    data     []string
    capacity int
    head     int
    size     int
}

func NewRingBuffer(capacity int) *RingBuffer {
    return &RingBuffer{data: make([]string, capacity), capacity: capacity}
}

func (rb *RingBuffer) Push(line string) {
    rb.data[rb.head] = line
    rb.head = (rb.head + 1) % rb.capacity
    if rb.size < rb.capacity {
        rb.size++
    }
}

func (rb *RingBuffer) Tail(n int) []string {
    if n > rb.size {
        n = rb.size
    }
    result := make([]string, n)
    for i := 0; i < n; i++ {
        idx := (rb.head - n + i) % rb.capacity
        if idx < 0 {
            idx += rb.capacity
        }
        result[i] = rb.data[idx]
    }
    return result
}

type Tailer struct {
    path   string
    buffer *RingBuffer
    pos    int64
}

func NewTailer(path string, maxLines int) *Tailer {
    return &Tailer{path: path, buffer: NewRingBuffer(maxLines)}
}

func (t *Tailer) Start() {
    f, err := os.Open(t.path)
    if err != nil {
        return
    }
    defer f.Close()
    
    scanner := bufio.NewScanner(f)
    scanner.Split(bufio.ScanLines)
    for scanner.Scan() {
        text := scanner.Text()
        if text != "" {
            t.buffer.Push(text)
        }
    }
    
    info, _ := os.Stat(t.path)
    if info != nil {
        t.pos = info.Size()
    }
}

func (t *Tailer) Tail(n int) []string {
    f, err := os.Open(t.path)
    if err != nil {
        return t.buffer.Tail(n)
    }
    defer f.Close()
    
    info, _ := f.Stat()
    if info != nil && info.Size() > t.pos {
        f.Seek(t.pos, 0)
        scanner := bufio.NewScanner(io.LimitReader(f, 1024*1024))
        scanner.Split(bufio.ScanLines)
        for scanner.Scan() {
            text := scanner.Text()
            if text != "" {
                t.buffer.Push(text)
            }
        }
        t.pos = info.Size()
    }
    return t.buffer.Tail(n)
}
