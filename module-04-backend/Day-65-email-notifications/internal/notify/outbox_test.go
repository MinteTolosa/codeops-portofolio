package notify

import (
	"context"
	"testing"
)

func TestOutboxEnqueueAndNext(t *testing.T) {
	outbox := NewOutbox()

	notification := Notification{
		Template: "order.confirmed",
		Data: map[string]any{
			"order_id": "ORD-001",
		},
	}

	added := outbox.Enqueue("order-001", notification)
	if !added {
		t.Fatal("expected notification to be added")
	}

	if got := outbox.PendingCount(); got != 1 {
		t.Fatalf("expected 1 pending notification, got %d", got)
	}

	item, err := outbox.Next(context.Background())
	if err != nil {
		t.Fatalf("Next returned an error: %v", err)
	}

	if item.Key != "order-001" {
		t.Fatalf("expected key order-001, got %q", item.Key)
	}

	if item.Notification.Template != "order.confirmed" {
		t.Fatalf(
			"expected order.confirmed template, got %q",
			item.Notification.Template,
		)
	}
}

func TestOutboxRejectsDuplicatePendingKey(t *testing.T) {
	outbox := NewOutbox()

	notification := Notification{
		Template: "order.confirmed",
	}

	if !outbox.Enqueue("order-001", notification) {
		t.Fatal("expected first notification to be added")
	}

	if outbox.Enqueue("order-001", notification) {
		t.Fatal("expected duplicate notification to be rejected")
	}

	if got := outbox.PendingCount(); got != 1 {
		t.Fatalf("expected 1 pending notification, got %d", got)
	}
}

func TestOutboxKeepsNotificationUntilMarkedSent(t *testing.T) {
	outbox := NewOutbox()

	notification := Notification{
		Template: "order.confirmed",
	}

	outbox.Enqueue("order-001", notification)

	// Taking an item must not remove it from the outbox.
	_, err := outbox.Next(context.Background())
	if err != nil {
		t.Fatalf("Next returned an error: %v", err)
	}

	if got := outbox.PendingCount(); got != 1 {
		t.Fatalf("expected notification to remain pending, got %d", got)
	}

	// Only successful delivery should remove it.
	outbox.MarkSent("order-001")

	if got := outbox.PendingCount(); got != 0 {
		t.Fatalf("expected 0 pending notifications, got %d", got)
	}
}

func TestOutboxAllowsKeyAfterPreviousItemIsSent(t *testing.T) {
	outbox := NewOutbox()

	notification := Notification{
		Template: "order.confirmed",
	}

	outbox.Enqueue("order-001", notification)
	outbox.MarkSent("order-001")

	if !outbox.Enqueue("order-001", notification) {
		t.Fatal("expected key to be reusable after the item was removed")
	}
}
