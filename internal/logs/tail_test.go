package logs

import (
    "fmt"
    "os"
    "testing"
)

func TestTailerReadsLines(t *testing.T) {
    tf, _ := os.CreateTemp("", "test-log")
    path := tf.Name()
    fmt.Fprintln(tf, "alpha")
    fmt.Fprintln(tf, "beta")
    fmt.Fprintln(tf, "gamma")
    tf.Close()
    defer os.Remove(path)

    tl := NewTailer(path, 100)
    tl.Start()
    lines := tl.Tail(50)

    if len(lines) != 3 {
        t.Fatalf("expected 3 lines, got %d: %v", len(lines), lines)
    }
    if lines[0] != "alpha" {
        t.Errorf("expected alpha, got %q", lines[0])
    }
    if lines[1] != "beta" {
        t.Errorf("expected beta, got %q", lines[1])
    }
    if lines[2] != "gamma" {
        t.Errorf("expected gamma, got %q", lines[2])
    }
}

func TestTailerTailNLines(t *testing.T) {
    tf, _ := os.CreateTemp("", "test-log")
    path := tf.Name()
    for i := 0; i < 10; i++ {
        fmt.Fprintln(tf, fmt.Sprintf("msg-%d", i))
    }
    tf.Close()
    defer os.Remove(path)

    tl := NewTailer(path, 100)
    tl.Start()
    tail := tl.Tail(3)

    if len(tail) != 3 {
        t.Fatalf("expected 3, got %d: %v", len(tail), tail)
    }
    if tail[0] != "msg-7" {
        t.Errorf("expected msg-7, got %q", tail[0])
    }
    if tail[2] != "msg-9" {
        t.Errorf("expected msg-9, got %q", tail[2])
    }
}

func TestTailerAppendsNewLines(t *testing.T) {
    tf, _ := os.CreateTemp("", "test-log")
    path := tf.Name()
    fmt.Fprintln(tf, "old-line")
    tf.Close()
    defer os.Remove(path)

    tl := NewTailer(path, 100)
    tl.Start()

    // Append more lines
    f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
    fmt.Fprintln(f, "new-1")
    fmt.Fprintln(f, "new-2")
    f.Close()

    lines := tl.Tail(50)
    if len(lines) != 3 {
        t.Fatalf("expected 3 after append, got %d: %v", len(lines), lines)
    }
    if lines[1] != "new-1" {
        t.Errorf("expected new-1, got %q", lines[1])
    }
    if lines[2] != "new-2" {
        t.Errorf("expected new-2, got %q", lines[2])
    }
}
