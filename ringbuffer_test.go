package ringbuffer

import (
	"testing"
)

func TestNewRingBuffer(t *testing.T) {
	rb, err := NewRingBuffer[int](5)
	if err != nil {
		t.Fatalf("unexpected error happened: %+v", err)
	}
	if rb.Cap() != 5 {
		t.Fatalf("expected cap 5, got %d", rb.Cap())
	}
	if !rb.IsEmpty() {
		t.Fatal("expected empty buffer")
	}
}

func TestNewRingBufferZeroCap(t *testing.T) {
	_, err := NewRingBuffer[int](0)
	if err == nil {
		t.Fatalf("capacity must be positive but creating succeeded: %+v", err)
	}
	if err != ErrBufferTooSmall {
		t.Fatalf("capacity error is incorrect got: %+v", err)
	}
}

func TestPushPop(t *testing.T) {
	rb, _ := NewRingBuffer[int](3)
	testSlice := []int{10, 20, 30}
	for _, v := range testSlice {
		_, overwrote := rb.Push(v)
		if overwrote {
			t.Fatalf("push %d: unexpected overwrite", v)
		}
	}

	for i, want := range testSlice {
		got, err := rb.Pop()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != want {
			t.Fatalf("expected %d, got %d at index: %d", want, got, i)
		}
	}
	if !rb.IsEmpty() {
		t.Fatal("expected empty")
	}

	if _, err := rb.Pop(); err != ErrBufferEmpty {
		t.Fatalf("expected ErrBufferEmpty, got %v", err)
	}
}

func TestPushOverwrite(t *testing.T) {
	rb, _ := NewRingBuffer[int](3)
	rb.Push(1)
	rb.Push(2)
	rb.Push(3)

	// Buffer is full; push should overwrite oldest (1).
	old, overwrote := rb.Push(4)
	if !overwrote || old != 1 {
		t.Fatalf("expected (1, true), got (%d, %v)", old, overwrote)
	}
	if got, _ := rb.Peek(); got != 2 {
		t.Fatalf("expected peek 2, got %d", got)
	}
	if rb.Len() != 3 {
		t.Fatalf("expected len 3, got %d", rb.Len())
	}

	// Non-full push should not overwrite.
	rb.Pop() // removes 2
	old, overwrote = rb.Push(5)
	if overwrote {
		t.Fatal("expected no overwrite after pop")
	}
	v, _ := rb.Pop()
	if v != 3 {
		t.Fatalf("expected 3, got %d", v)
	}
}

func TestWraparound(t *testing.T) {
	rb, _ := NewRingBuffer[int](3)
	rb.Push(1)
	rb.Push(2)
	rb.Push(3)
	rb.Pop()   // removes 1 — writePos=0, readPos=1
	rb.Push(4) // wraps around to index 0

	got := rb.ToSlice()
	want := []int{2, 3, 4}
	if len(got) != len(want) {
		t.Fatalf("len mismatch: %v vs %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("at %d: expected %d, got %d", i, want[i], got[i])
		}
	}
}

func TestPeek(t *testing.T) {
	rb, _ := NewRingBuffer[int](3)
	if _, err := rb.Peek(); err != ErrBufferEmpty {
		t.Fatalf("expected ErrBufferEmpty, got %v", err)
	}

	rb.Push(5)
	rb.Push(10)
	v, err := rb.Peek()
	if err != nil || v != 5 {
		t.Fatalf("expected (5, nil), got (%d, %v)", v, err)
	}
	// Peek should not remove
	v, err = rb.Peek()
	if err != nil || v != 5 {
		t.Fatalf("expected (5, nil) after second peek, got (%d, %v)", v, err)
	}
}

func TestPeekAt(t *testing.T) {
	rb, _ := NewRingBuffer[int](4)
	rb.Push(10)
	rb.Push(20)
	rb.Push(30)

	v, err := rb.PeekAt(0)
	if err != nil || v != 10 {
		t.Fatalf("PeekAt(0): expected (10, nil), got (%d, %v)", v, err)
	}
	v, err = rb.PeekAt(2)
	if err != nil || v != 30 {
		t.Fatalf("PeekAt(2): expected (30, nil), got (%d, %v)", v, err)
	}
	_, err = rb.PeekAt(3)
	if err == nil {
		t.Fatal("expected error for out-of-range PeekAt")
	}
}

func TestReset(t *testing.T) {
	rb, _ := NewRingBuffer[int](3)
	rb.Push(1)
	rb.Push(2)
	rb.Reset()
	if !rb.IsEmpty() {
		t.Fatal("expected empty after reset")
	}
	if rb.Len() != 0 {
		t.Fatal("expected len 0 after reset")
	}
}

func TestToSlice(t *testing.T) {
	rb, _ := NewRingBuffer[int](5)
	rb.Push(1)
	rb.Push(2)
	rb.Push(3)
	rb.Pop() // removes 1
	rb.Push(4)
	rb.Push(5)

	got := rb.ToSlice()
	want := []int{2, 3, 4, 5}
	if len(got) != len(want) {
		t.Fatalf("len mismatch: %v vs %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("at %d: expected %d, got %d", i, want[i], got[i])
		}
	}
}

func TestLen(t *testing.T) {
	rb, _ := NewRingBuffer[int](4)
	if rb.Len() != 0 {
		t.Fatal("expected len 0")
	}
	rb.Push(1)
	if rb.Len() != 1 {
		t.Fatal("expected len 1")
	}
	rb.Push(2)
	rb.Pop()
	if rb.Len() != 1 {
		t.Fatal("expected len 1 after pop")
	}
}

func TestGenericString(t *testing.T) {
	rb, _ := NewRingBuffer[string](3)
	rb.Push("foo")
	rb.Push("bar")
	rb.Push("baz")

	old, overwrote := rb.Push("qux")
	if !overwrote || old != "foo" {
		t.Fatalf("expected (\"foo\", true), got (%q, %v)", old, overwrote)
	}

	got := rb.ToSlice()
	want := []string{"bar", "baz", "qux"}
	if len(got) != len(want) {
		t.Fatalf("len mismatch: %v vs %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("at %d: expected %q, got %q", i, want[i], got[i])
		}
	}

	v, err := rb.Pop()
	if err != nil || v != "bar" {
		t.Fatalf("expected (\"bar\", nil), got (%q, %v)", v, err)
	}
}
