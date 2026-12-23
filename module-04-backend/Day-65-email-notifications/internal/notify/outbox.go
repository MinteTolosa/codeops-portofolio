package notify

import (
	"context"
	"sync"
)

type OutboxItem struct {
	Key          string
	Notification Notification
}

type Outbox struct {
	mu      sync.Mutex
	pending []OutboxItem
	known   map[string]struct{}
	wake    chan struct{}
}

func NewOutbox() *Outbox {
	return &Outbox{
		known: make(map[string]struct{}),
		wake:  make(chan struct{}, 1),
	}
}

// Enqueue adds a notification unless the same key is already pending.
func (o *Outbox) Enqueue(key string, notification Notification) bool {
	o.mu.Lock()
	defer o.mu.Unlock()

	if _, exists := o.known[key]; exists {
		return false
	}

	o.known[key] = struct{}{}
	o.pending = append(o.pending, OutboxItem{
		Key:          key,
		Notification: notification,
	})

	// Wake the worker without blocking if it is already awake.
	select {
	case o.wake <- struct{}{}:
	default:
	}

	return true
}

// Next returns the oldest pending notification.
// It does not remove it: failed notifications must remain pending.
func (o *Outbox) Next(ctx context.Context) (OutboxItem, error) {
	for {
		o.mu.Lock()

		if len(o.pending) > 0 {
			item := o.pending[0]
			o.mu.Unlock()
			return item, nil
		}

		o.mu.Unlock()

		select {
		case <-ctx.Done():
			return OutboxItem{}, ctx.Err()
		case <-o.wake:
		}
	}
}

// MarkSent removes a notification only after successful delivery.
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

// PendingCount reports how many notifications are waiting.
func (o *Outbox) PendingCount() int {
	o.mu.Lock()
	defer o.mu.Unlock()

	return len(o.pending)
}
