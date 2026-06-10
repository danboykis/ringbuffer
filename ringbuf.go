package ringbuffer

import (
	"errors"
	"fmt"
	"sync"
)

var ErrBufferEmpty = errors.New("ring buffer: buffer is empty")
var ErrBufferTooSmall = errors.New("ring buffer: buffer capacity too small")

type RingBuffer[T any] struct {
	buf      []T
	size     int // total capacity
	writePos int // next write position
	readPos  int // next read position
	count    int // number of elements currently stored
	lock     *sync.RWMutex
}

func NewRingBuffer[T any](capacity int) (*RingBuffer[T], error) {
	if capacity <= 0 {
		return nil, ErrBufferTooSmall
	}
	return &RingBuffer[T]{
		buf:  make([]T, capacity),
		size: capacity,
		lock: &sync.RWMutex{},
	}, nil
}

func (r *RingBuffer[T]) Len() int {
	return r.count
}

func (r *RingBuffer[T]) Cap() int {
	return r.size
}

func (r *RingBuffer[T]) IsEmpty() bool {
	return r.count == 0
}

func getZero[T any]() T {
	var result T
	return result
}

func inc(n, size int) int {
	return moduloAdd(n, 1, size)
}

func moduloAdd(a, b, size int) int {
	return (a + b) % size
}

// Push adds an element to the buffer. If the buffer is full, the oldest element is overwritten and returned along with true.
func (r *RingBuffer[T]) Push(v T) (T, bool) {
	r.lock.Lock()
	defer r.lock.Unlock()

	if r.count == r.size {
		old := r.buf[r.readPos]
		r.buf[r.writePos] = v
		r.writePos = inc(r.writePos, r.size)
		r.readPos = inc(r.readPos, r.size)
		return old, true
	}
	r.buf[r.writePos] = v
	r.writePos = inc(r.writePos, r.size)
	r.count++
	return getZero[T](), false
}

func (r *RingBuffer[T]) Pop() (T, error) {
	r.lock.Lock()
	defer r.lock.Unlock()

	if r.IsEmpty() {
		return getZero[T](), ErrBufferEmpty
	}
	v := r.buf[r.readPos]
	r.buf[r.readPos] = getZero[T]()
	r.readPos = inc(r.readPos, r.size)
	r.count--
	return v, nil
}

func (r *RingBuffer[T]) Peek() (T, error) {
	r.lock.RLock()
	defer r.lock.RUnlock()

	if r.IsEmpty() {
		return getZero[T](), ErrBufferEmpty
	}
	return r.buf[r.readPos], nil
}

func (r *RingBuffer[T]) PeekAt(i int) (T, error) {
	r.lock.RLock()
	defer r.lock.RUnlock()

	if i < 0 || i >= r.count {
		return getZero[T](), fmt.Errorf("ring buffer: index %d out of range [0, %d)", i, r.count)
	}
	return r.buf[i], nil
}

func (r *RingBuffer[T]) ToSlice() []T {
	r.lock.RLock()
	defer r.lock.RUnlock()

	out := make([]T, r.count)
	for i := 0; i < r.count; i++ {
		out[i] = r.buf[moduloAdd(r.readPos, i, r.size)]
	}
	return out
}

func (r *RingBuffer[T]) Reset() {
	r.lock.Lock()
	defer r.lock.Unlock()

	zero := getZero[T]()
	for i := range r.buf {
		r.buf[i] = zero
	}
	r.writePos = 0
	r.readPos = 0
	r.count = 0
}
