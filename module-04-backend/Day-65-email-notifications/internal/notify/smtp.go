package notify

import (
	"context"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
)

type SMTPNotifier struct {
	addr      string
	from      string
	templates *Templates
}

func NewSMTPNotifier(addr, from string, templates *Templates) *SMTPNotifier {
	return &SMTPNotifier{
		addr:      addr,
		from:      from,
		templates: templates,
	}
}

func (n *SMTPNotifier) Send(ctx context.Context, notification Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if notification.To.Email == "" {
		return fmt.Errorf("recipient email is required")
	}

	from, err := mail.ParseAddress(n.from)
	if err != nil {
		return fmt.Errorf("invalid sender email: %w", err)
	}

	to, err := mail.ParseAddress(notification.To.Email)
	if err != nil {
		return fmt.Errorf("invalid recipient email: %w", err)
	}

	if strings.ContainsAny(from.Address, "\r\n") ||
		strings.ContainsAny(to.Address, "\r\n") {
		return fmt.Errorf("email address contains invalid characters")
	}

	var email RenderedEmail

	switch notification.Template {
	case "order.confirmed":
		email, err = n.templates.RenderOrderConfirmation(
			OrderConfirmationData{
				OrderID: fmt.Sprint(notification.Data["order_id"]),
				Area:    fmt.Sprint(notification.Data["area"]),
			},
		)
		if err != nil {
			return fmt.Errorf("render order confirmation: %w", err)
		}

	case "restaurant.new_order":
		totalSantim, ok := notification.Data["total_santim"].(int)
		if !ok {
			return fmt.Errorf("restaurant notification has invalid total")
		}

		email, err = n.templates.RenderRestaurantNewOrder(
			RestaurantNewOrderData{
				OrderID:     fmt.Sprint(notification.Data["order_id"]),
				Area:        fmt.Sprint(notification.Data["area"]),
				TotalSantim: totalSantim,
			},
		)
		if err != nil {
			return fmt.Errorf("render restaurant notification: %w", err)
		}

	default:
		return fmt.Errorf("unsupported email template: %s", notification.Template)
	}

	mimeMessage, err := BuildMIME(email)
	if err != nil {
		return fmt.Errorf("build email message: %w", err)
	}

	var message strings.Builder

	fmt.Fprintf(&message, "From: %s\r\n", from.String())
	fmt.Fprintf(&message, "To: %s\r\n", to.String())
	message.Write(mimeMessage)

	host, _, err := net.SplitHostPort(n.addr)
	if err != nil {
		return fmt.Errorf("invalid SMTP address: %w", err)
	}

	dialer := net.Dialer{
		Timeout: 10 * time.Second,
	}

	conn, err := dialer.DialContext(ctx, "tcp", n.addr)
	if err != nil {
		return fmt.Errorf("connect to SMTP server: %w", err)
	}
	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return fmt.Errorf("set SMTP deadline: %w", err)
		}
	}

	stop := context.AfterFunc(ctx, func() {
		conn.Close()
	})
	defer stop()

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("create SMTP client: %w", err)
	}
	defer client.Close()

	if err := client.Mail(from.Address); err != nil {
		return fmt.Errorf("set sender: %w", err)
	}

	if err := client.Rcpt(to.Address); err != nil {
		return fmt.Errorf("set recipient: %w", err)
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("start SMTP message: %w", err)
	}

	if _, err := writer.Write([]byte(message.String())); err != nil {
		writer.Close()
		return fmt.Errorf("write SMTP message: %w", err)
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("finish SMTP message: %w", err)
	}

	return nil
}
