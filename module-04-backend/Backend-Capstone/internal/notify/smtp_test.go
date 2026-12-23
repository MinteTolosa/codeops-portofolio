package notify

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestSMTPNotifierSendsEmail(t *testing.T) {
	addr := os.Getenv("MAILHOG_ADDR")
	if addr == "" {
		t.Skip("set MAILHOG_ADDR to run the MailHog integration test")
	}

	templates, err := NewTemplates()
	if err != nil {
		t.Fatal(err)
	}

	notifier := NewSMTPNotifier(
		addr,
		"orders@addis-eats.test",
		templates,
	)

	notification := Notification{
		To: Recipient{
			Email: "customer@example.test",
		},
		Template: "order.confirmed",
		Data: map[string]any{
			"order_id": "ORD-TEST-001",
			"area":     "Bole",
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := notifier.Send(ctx, notification); err != nil {
		t.Fatalf("send email: %v", err)
	}
}
