package main

import (
	"context"
	"errors"
	"math/rand"
	"net"
	"net/textproto"
	"time"

	"github.com/MinteTolosa/addis-eats-backend/internal/notify"
)

const maxNotificationAttempts = 4

func (app *application) sendNotificationInBackground(notification notify.Notification) {
	key, hasKey := notificationDeduplicationKey(notification)

	if hasKey {
		app.notificationMu.Lock()

		if app.activeNotifications == nil {
			app.activeNotifications = make(map[string]struct{})
		}
		if app.sentNotifications == nil {
			app.sentNotifications = make(map[string]struct{})
		}

		_, alreadyActive := app.activeNotifications[key]
		_, alreadySent := app.sentNotifications[key]

		if alreadyActive || alreadySent {
			app.notificationMu.Unlock()
			app.logger.Info("duplicate notification skipped", "key", key)
			return
		}

		app.activeNotifications[key] = struct{}{}
		app.notificationMu.Unlock()
	}

	app.backgroundWG.Add(1)

	go func() {
		defer app.backgroundWG.Done()

		succeeded := false

		defer func() {
			if !hasKey {
				return
			}

			app.notificationMu.Lock()
			defer app.notificationMu.Unlock()

			delete(app.activeNotifications, key)

			if succeeded {
				app.sentNotifications[key] = struct{}{}
			}
		}()

		defer func() {
			if recovered := recover(); recovered != nil {
				app.logger.Error(
					"notification worker panicked",
					"panic", recovered,
				)
			}
		}()

		ctx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := app.sendNotificationWithRetry(ctx, notification); err != nil {
			app.logger.Error(
				"background notification failed",
				"template", notification.Template,
				"error", err,
			)
			return
		}

		succeeded = true
	}()
}

func notificationDeduplicationKey(n notify.Notification) (string, bool) {
	orderID, ok := n.Data["order_id"].(string)
	if !ok || orderID == "" || n.Template == "" {
		return "", false
	}

	return n.Template + ":" + orderID, true
}

func (app *application) sendNotificationWithRetry(
	ctx context.Context,
	notification notify.Notification,
) error {
	var lastErr error

	for attempt := 1; attempt <= maxNotificationAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		lastErr = app.notifier.Send(ctx, notification)

		if lastErr == nil {
			return nil
		}

		if !isRetryableNotificationError(lastErr) {
			return lastErr
		}

		if attempt == maxNotificationAttempts {
			break
		}

		delay := notificationRetryDelay(attempt)

		app.logger.Warn(
			"temporary notification failure; retrying",
			"attempt", attempt,
			"next_attempt", attempt+1,
			"delay", delay,
			"error", lastErr,
		)

		timer := time.NewTimer(delay)

		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}

	return lastErr
}

func isRetryableNotificationError(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) {
		return false
	}

	var smtpErr *textproto.Error
	if errors.As(err, &smtpErr) {
		return smtpErr.Code >= 400 && smtpErr.Code < 500
	}

	var netErr net.Error
	if errors.As(err, &netErr) {
		return netErr.Timeout() || netErr.Temporary()
	}

	var temporaryErr interface {
		Temporary() bool
	}
	if errors.As(err, &temporaryErr) {
		return temporaryErr.Temporary()
	}

	return false
}

func notificationRetryDelay(attempt int) time.Duration {
	base := time.Second * time.Duration(1<<(attempt-1))

	half := base / 2
	return half + time.Duration(rand.Int63n(int64(base)))
}

func (app *application) waitForNotifications() {
	app.backgroundWG.Wait()
}
