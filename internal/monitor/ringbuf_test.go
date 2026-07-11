package monitor

import "testing"

func TestRingBufferEmpty(t *testing.T) {
    rb := NewRingBuffer(10)
    if len(rb.All()) != 0 { t.Errorf("expected empty, got %d items", len(rb.All())) }
}

func TestRingBufferPushWithinCapacity(t *testing.T) {
    rb := NewRingBuffer(5)
    for i := 0; i < 3; i++ { rb.Push(Snapshot{CPUPercent: float64(i)}) }
    all := rb.All()
    if len(all) != 3 { t.Fatalf("expected 3, got %d", len(all)) }
    if all[0].CPUPercent != 0 || all[1].CPUPercent != 1 || all[2].CPUPercent != 2 {
        t.Errorf("unexpected values: %+v", all)
    }
}

func TestRingBufferOverflowWraps(t *testing.T) {
    rb := NewRingBuffer(3)
    for i := 0; i < 5; i++ { rb.Push(Snapshot{CPUPercent: float64(i)}) }
    all := rb.All()
    if len(all) != 3 { t.Fatalf("expected 3 after overflow, got %d", len(all)) }
    if all[0].CPUPercent != 2 || all[1].CPUPercent != 3 || all[2].CPUPercent != 4 {
        t.Errorf("unexpected: %+v", all)
    }
}

func TestRingBufferTail(t *testing.T) {
    rb := NewRingBuffer(5)
    for i := 0; i < 5; i++ { rb.Push(Snapshot{CPUPercent: float64(i)}) }
    tail := rb.Tail(2)
    if len(tail) != 2 { t.Fatalf("expected 2, got %d", len(tail)) }
    if tail[0].CPUPercent != 3 || tail[1].CPUPercent != 4 {
        t.Errorf("unexpected tail: %+v", tail)
    }
}

func TestRingBufferTailLargerThanSize(t *testing.T) {
    rb := NewRingBuffer(10)
    for i := 0; i < 3; i++ { rb.Push(Snapshot{CPUPercent: float64(i)}) }
    tail := rb.Tail(100)
    if len(tail) != 3 { t.Fatalf("expected 3, got %d", len(tail)) }
}
