package main

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"
	"errors"
	"net"
	"sync/atomic"
	

	"github.com/MinteTolosa/addis-eats-backend/internal/notify"
)

type panicNotifier struct{}

func (p *panicNotifier) Send(
	_ context.Context,
	_ notify.Notification,
) error {
	panic("simulated notification worker panic")
}

type blockingNotifier struct {
	started chan struct{}
	release chan struct{}
}

func (b *blockingNotifier) Send(
	ctx context.Context,
	_ notify.Notification,
) error {
	close(b.started)

	select {
	case <-b.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func newTestApplication(notifier notify.Notifier) *application {
	return &application{
		logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		notifier: notifier,
	}
}

func TestBackgroundNotificationRecoversFromPanic(t *testing.T) {
	app := newTestApplication(&panicNotifier{})

	app.sendNotificationInBackground(notify.Notification{
		Template: "order.confirmed",
	})

	// Wait until the background task finishes.
	app.waitForNotifications()

	// Reaching this point means the panic was recovered.
}

func TestWaitForNotificationsWaitsForActiveWorker(t *testing.T) {
	notifier := &blockingNotifier{
		started: make(chan struct{}),
		release: make(chan struct{}),
	}

	app := newTestApplication(notifier)

	app.sendNotificationInBackground(notify.Notification{
		Template: "order.confirmed",
	})

	// Make sure the worker has started.
	select {
	case <-notifier.started:
	case <-time.After(2 * time.Second):
		t.Fatal("background worker did not start")
	}

	waitFinished := make(chan struct{})

	go func() {
		app.waitForNotifications()
		close(waitFinished)
	}()

	// The worker is still blocked, so shutdown must still be waiting.
	select {
	case <-waitFinished:
		t.Fatal("wait returned before the notification finished")
	case <-time.After(100 * time.Millisecond):
		// Expected: the worker is still running.
	}

	// Allow the notification to finish.
	close(notifier.release)

	select {
	case <-waitFinished:
		// Expected: shutdown wait has completed.
	case <-time.After(2 * time.Second):
		t.Fatal("wait did not finish after the notification completed")
	}
}
type sequenceNotifier struct {
    calls    atomic.Int32
    failures int32
    err      error
}

func (n *sequenceNotifier) Send(
    _ context.Context,
    _ notify.Notification,
) error {
    call := n.calls.Add(1)

    if call <= n.failures {
        return n.err
    }

    return nil
}

func TestNotificationRetriesTemporaryFailures(t *testing.T) {
    notifier := &sequenceNotifier{
        failures: 2,
        err:      &net.DNSError{IsTimeout: true},
    }

    app := newTestApplication(notifier)

    app.sendNotificationInBackground(notify.Notification{
        Template: "order.confirmed",
        Data: map[string]any{
            "order_id": "ORD-RETRY-001",
        },
    })

    app.waitForNotifications()

    if got := notifier.calls.Load(); got != 3 {
        t.Fatalf("expected 3 attempts, got %d", got)
    }

    if len(app.sentNotifications) != 1 {
        t.Fatal("expected successful notification to be recorded")
    }
}

func TestNotificationDoesNotRetryPermanentFailure(t *testing.T) {
    notifier := &sequenceNotifier{
        failures: 4,
        err:      errors.New("invalid recipient"),
    }

    app := newTestApplication(notifier)

    app.sendNotificationInBackground(notify.Notification{
        Template: "order.confirmed",
        Data: map[string]any{
            "order_id": "ORD-PERMANENT-001",
        },
    })

    app.waitForNotifications()

    if got := notifier.calls.Load(); got != 1 {
        t.Fatalf("expected 1 attempt, got %d", got)
    }
}

func TestDuplicateNotificationIsSentOnlyOnce(t *testing.T) {
    notifier := &sequenceNotifier{}
    app := newTestApplication(notifier)

    notification := notify.Notification{
        Template: "order.confirmed",
        Data: map[string]any{
            "order_id": "ORD-DUPLICATE-001",
        },
    }

    app.sendNotificationInBackground(notification)
    app.sendNotificationInBackground(notification)

    app.waitForNotifications()

    if got := notifier.calls.Load(); got != 1 {
        t.Fatalf("expected 1 notification, got %d", got)
    }
}