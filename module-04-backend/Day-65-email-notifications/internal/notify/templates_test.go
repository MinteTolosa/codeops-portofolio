package notify

import (
	"strings"
	"testing"
)

func TestRenderOrderConfirmation(t *testing.T) {
	templates, err := NewTemplates()
	if err != nil {
		t.Fatal(err)
	}

	email, err := templates.RenderOrderConfirmation(
		OrderConfirmationData{
			OrderID: "ORD-12345",
			Area:    "Bole",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if email.Subject != "Your Addis Eats order is confirmed" {
		t.Errorf("unexpected subject: %q", email.Subject)
	}

	if !strings.Contains(email.HTML, "ORD-12345") {
		t.Error("HTML email does not contain the order ID")
	}

	if !strings.Contains(email.PlainText, "ORD-12345") {
		t.Error("plain-text email does not contain the order ID")
	}

	if !strings.Contains(email.HTML, "Bole") {
		t.Error("HTML email does not contain the delivery area")
	}

	if !strings.Contains(email.PlainText, "Bole") {
		t.Error("plain-text email does not contain the delivery area")
	}
}

func TestHTMLTemplateEscapesUntrustedContent(t *testing.T) {
	templates, err := NewTemplates()
	if err != nil {
		t.Fatal(err)
	}

	maliciousArea := `<script>alert("hacked")</script>`

	email, err := templates.RenderOrderConfirmation(
		OrderConfirmationData{
			OrderID: "ORD-12345",
			Area:    maliciousArea,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(email.HTML, maliciousArea) {
		t.Error("HTML template did not escape dangerous content")
	}

	if !strings.Contains(email.PlainText, maliciousArea) {
		t.Error("plain-text template should preserve ordinary text")
	}
}

func TestHTMLTemplateEscapesDishName(t *testing.T) {
	templates, err := NewTemplates()
	if err != nil {
		t.Fatal(err)
	}

	maliciousDishName := `<script>alert("hacked")</script>`

	email, err := templates.RenderOrderConfirmation(OrderConfirmationData{
		OrderID:  "ORD-TEST-002",
		Area:     "Bole",
		DishName: maliciousDishName,
	})
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(email.HTML, maliciousDishName) {
		t.Error("HTML email contains unescaped script content")
	}

	if !strings.Contains(email.HTML, "&lt;script&gt;") {
		t.Error("HTML email did not escape the script tag")
	}

	if !strings.Contains(email.PlainText, maliciousDishName) {
		t.Error("plain-text email should preserve the original dish name")
	}
}

func TestRenderRestaurantNewOrder(t *testing.T) {
	templates, err := NewTemplates()
	if err != nil {
		t.Fatal(err)
	}

	email, err := templates.RenderRestaurantNewOrder(
		RestaurantNewOrderData{
			OrderID:     "ORD-123",
			Area:        "Bole",
			TotalSantim: 45000,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if email.Subject == "" {
		t.Error("expected restaurant email subject")
	}

	if !strings.Contains(email.PlainText, "ORD-123") {
		t.Error("plain text email should contain order ID")
	}

	if !strings.Contains(email.HTML, "Bole") {
		t.Error("HTML email should contain delivery area")
	}

	if !strings.Contains(email.PlainText, "45000") {
		t.Error("plain text email should contain order total")
	}
}
