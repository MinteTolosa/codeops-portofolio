package order

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestOrderLogValueRedactsPhone(t *testing.T) {
	var output bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&output, nil))

	o := Order{
		ID:       "test-order-001",
		Area:     "Bole",
		Phone:    Phone("0911223344"),
		Total:    65000,
		PlacedAt: time.Now(),
		Status:   StatusPlaced,
	}

	logger.Info("order created", "order", o)

	logOutput := output.String()

	if strings.Contains(logOutput, "0911223344") {
		t.Fatal("log output contains the full phone number")
	}

	if !strings.Contains(logOutput, "******44") {
		t.Fatalf("redacted phone number not found: %s", logOutput)
	}
}
