package notify

import (
	"context"
	"log/slog"

	"github.com/MinteTolosa/addis-eats-backend/internal/user"
)

type Recipient struct {
	UserID string
	Email  string
	Phone  user.Phone
}

type Notification struct {
	To       Recipient
	Template string
	Data     map[string]any
}

type Notifier interface {
	Send(ctx context.Context, n Notification) error
}

type LogNotifier struct {
	logger *slog.Logger
}

func NewLogNotifier(logger *slog.Logger) *LogNotifier {
	return &LogNotifier{
		logger: logger,
	}
}

func (n *LogNotifier) Send(ctx context.Context, notification Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	n.logger.Info(
		"notification sent",
		"user_id", notification.To.UserID,
		"phone", notification.To.Phone,
		"template", notification.Template,
		"data", notification.Data,
	)

	return nil
}
