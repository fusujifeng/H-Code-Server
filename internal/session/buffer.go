package session

import (
	"sync"
	"time"
)

type MessageItem struct {
	Seq       int64  `json:"seq"`
	Type      string `json:"type"`
	Payload   string `json:"payload"`
	Timestamp int64  `json:"timestamp"`
}

type RingBuffer struct {
	mu      sync.Mutex
	buf     []MessageItem
	size    int
	head    int
	count   int
	nextSeq int64
	ttl     time.Duration
}

func NewRingBuffer(size int, ttl time.Duration) *RingBuffer {
	return &RingBuffer{
		buf:  make([]MessageItem, size),
		size: size,
		ttl:  ttl,
	}
}

func (rb *RingBuffer) Push(msg MessageItem) {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	msg.Seq = rb.nextSeq
	rb.nextSeq++
	rb.buf[rb.head] = msg
	rb.head = (rb.head + 1) % rb.size
	if rb.count < rb.size {
		rb.count++
	}
}

func (rb *RingBuffer) GetSince(lastSeq int64) []MessageItem {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	if rb.count == 0 {
		return nil
	}
	cutoff := time.Now().Add(-rb.ttl).Unix()
	var result []MessageItem
	start := (rb.head - rb.count + rb.size) % rb.size
	for i := 0; i < rb.count; i++ {
		idx := (start + i) % rb.size
		msg := rb.buf[idx]
		if msg.Seq > lastSeq && msg.Timestamp >= cutoff {
			result = append(result, msg)
		}
	}
	return result
}

type BufferHub struct {
	mu      sync.Mutex
	buffers map[string]*RingBuffer
	size    int
	ttl     time.Duration
}

func NewBufferHub(size int, ttl time.Duration) *BufferHub {
	return &BufferHub{
		buffers: make(map[string]*RingBuffer),
		size:    size,
		ttl:     ttl,
	}
}

func (bh *BufferHub) Get(pairCode string) *RingBuffer {
	bh.mu.Lock()
	defer bh.mu.Unlock()
	if b, ok := bh.buffers[pairCode]; ok {
		return b
	}
	b := NewRingBuffer(bh.size, bh.ttl)
	bh.buffers[pairCode] = b
	return b
}

func (bh *BufferHub) Remove(pairCode string) {
	bh.mu.Lock()
	defer bh.mu.Unlock()
	delete(bh.buffers, pairCode)
}
