package notify

import (
	"context"
	"errors"
	"sync"
)

var ErrOutboxClosed = errors.New("notification outbox is closed")

type OutboxItem struct {
	Key          string
	Notification Notification
}

type Outbox struct {
	mu      sync.Mutex
	pending []OutboxItem
	known   map[string]struct{}
	wake    chan struct{}
	closed  bool
}

func NewOutbox() *Outbox {
	return &Outbox{
		known: make(map[string]struct{}),
		wake:  make(chan struct{}, 1),
	}
}

func (o *Outbox) Enqueue(key string, notification Notification) bool {
	o.mu.Lock()
	defer o.mu.Unlock()

	if o.closed {
		return false
	}

	if _, exists := o.known[key]; exists {
		return false
	}

	o.known[key] = struct{}{}
	o.pending = append(o.pending, OutboxItem{
		Key:          key,
		Notification: notification,
	})

	select {
	case o.wake <- struct{}{}:
	default:
	}

	return true
}

func (o *Outbox) Next(ctx context.Context) (OutboxItem, error) {
	for {
		o.mu.Lock()

		if len(o.pending) > 0 {
			item := o.pending[0]
			o.mu.Unlock()
			return item, nil
		}

		if o.closed {
			o.mu.Unlock()
			return OutboxItem{}, ErrOutboxClosed
		}

		o.mu.Unlock()

		select {
		case <-ctx.Done():
			return OutboxItem{}, ctx.Err()
		case <-o.wake:
		}
	}
}

func (o *Outbox) MarkSent(key string) {
	o.mu.Lock()
	defer o.mu.Unlock()

	for i, item := range o.pending {
		if item.Key == key {
			o.pending = append(o.pending[:i], o.pending[i+1:]...)
			delete(o.known, key)
			return
		}
	}
}

func (o *Outbox) PendingCount() int {
	o.mu.Lock()
	defer o.mu.Unlock()

	return len(o.pending)
}

func (o *Outbox) Close() {
	o.mu.Lock()
	defer o.mu.Unlock()

	if o.closed {
		return
	}

	o.closed = true

	select {
	case o.wake <- struct{}{}:
	default:
	}
}

func (o *Outbox) IsClosed() bool {
	o.mu.Lock()
	defer o.mu.Unlock()

	return o.closed
}
