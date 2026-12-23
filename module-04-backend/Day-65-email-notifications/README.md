# Day 65 — Email and Notifications

## Project Overview

This project implements an email and notification system for the Addis Eats Go backend.

The goal is to notify users about important application events without making the main HTTP request depend on successful notification delivery.

For example, when a customer creates an order, the order should still be created even if the notification service is temporarily unavailable.

## Learning Objectives

- Understand SMTP and email provider APIs.
- Understand SPF, DKIM, and DMARC.
- Design a reusable notification interface.
- Create HTML and plain-text email templates.
- Send multipart email messages.
- Test email delivery using MailHog.
- Handle background notification processing.
- Recover from worker panics.
- Implement retry logic and duplicate prevention.
- Understand the in-memory outbox pattern.

---

## 1. Notification Architecture

### Notification interface

Location: `internal/notify/notify.go`

Implemented:

- `Recipient`: identifies the notification recipient.
- `Notification`: contains recipient, template name, and data.
- `Notifier`: common interface for notification providers.
- `LogNotifier`: logs notifications for local development and testing.

The interface allows the application to switch between notification providers without changing order-handling code.

### Why use an interface?

The application can use different notification implementations:

- LogNotifier for development and tests.
- SMTPNotifier for SMTP delivery.
- Other providers can be added later.

---

## 2. Email Templates and MIME Messages

Locations:

- `internal/notify/templates.go`
- `internal/notify/templates/`

Implemented:

- HTML email template.
- Plain-text email template.
- Email subject template.
- Template parsing at initialization.
- Embedded templates using `go:embed`.
- Rendering with `html/template` and `text/template`.
- Multipart alternative MIME message generation.
- UTF-8 email content.
- HTML escaping for untrusted values.

### Security

HTML templates use `html/template` to escape untrusted content.

Tests verify that malicious HTML and script content are escaped rather than rendered as executable markup.

### MIME structure

The email contains:

1. Plain-text alternative.
2. HTML alternative.

Email clients can select the format they support.

---

## 3. SMTP Integration and Local Email Testing

Locations:

- `internal/notify/smtp.go`
- `internal/notify/smtp_test.go`
- `compose.yaml`

Implemented:

- SMTP notifier.
- SMTP message construction.
- Sender and recipient validation.
- Context-aware SMTP connection handling.
- MailHog integration test.

### MailHog development environment

SMTP server: `localhost:1025`

Web interface: `http://localhost:8025`

Start MailHog:

```bash
docker compose up -d
```

Check its status:

```bash
docker compose ps
```

Run the SMTP integration test:

```bash
MAILHOG_ADDR=localhost:1025 GOTOOLCHAIN=local go1.27.5 test ./internal/notify -run TestSMTPNotifierSendsEmail -v
```

MailHog is used for local testing, not production email delivery.

---

## 4. Background Notification Processing

Location: `cmd/api/notifications.go`

Implemented:

- Background notification execution using goroutines.
- Independent notification context with a 10-second timeout.
- Panic recovery inside the worker goroutine.
- WaitGroup synchronization.
- Graceful application shutdown.

The order request does not wait for email delivery.

### Important design principle

A notification failure must not undo a successfully created order.

The application logs notification failures separately.

---

## 5. Retry and Duplicate Prevention

Location: `cmd/api/notifications.go`

Implemented:

- Maximum of four notification attempts.
- Exponential backoff.
- Random jitter.
- Retry classification for temporary errors.
- No retries for permanent errors.
- Active notification tracking.
- Successfully sent notification tracking.
- Deduplication key based on notification template and order ID.

### Retry strategy

The retry delays use an exponential sequence with jitter.

Temporary failures can be retried, while permanent failures are not repeatedly attempted.

### Tests

- `TestNotificationRetriesTemporaryFailures`
- `TestNotificationDoesNotRetryPermanentFailure`
- `TestDuplicateNotificationIsSentOnlyOnce`

---

## 6. In-Memory Outbox

Location:

- `internal/notify/outbox.go`
- `internal/notify/outbox_test.go`

Implemented:

- Thread-safe in-memory outbox.
- Notification enqueue operation.
- Duplicate pending-key rejection.
- Retrieval of the oldest pending notification.
- Explicit removal after successful processing.
- Pending notification count.

### Outbox behavior

A notification remains pending after retrieval.

It is removed only when `MarkSent` is called after successful delivery.

This separates notification storage from notification delivery.

### Tests

- `TestOutboxEnqueueAndNext`
- `TestOutboxRejectsDuplicatePendingKey`
- `TestOutboxKeepsNotificationUntilMarkedSent`
- `TestOutboxAllowsKeyAfterPreviousItemIsSent`

### Current limitation

The outbox currently stores notifications in application memory.

Pending notifications are lost when the application process stops or restarts.

A database-backed outbox is required for durable persistence.

---

## 7. Testing

Run notification package tests:

```bash
GOTOOLCHAIN=local go1.27.5 test ./internal/notify -v
```

Run all application tests:

```bash
GOTOOLCHAIN=local go1.27.5 test ./...
```

Run race detection:

```bash
GOTOOLCHAIN=local go1.27.5 test -race ./...
```

Check formatting and whitespace:

```bash
gofmt -w internal/notify/*.go cmd/api/*.go
git diff --check
```

---

## 8. Implementation Status

| Component | Status |
|---|---|
| Notification interface | Completed |
| LogNotifier | Completed |
| Email templates | Completed |
| HTML escaping | Completed |
| MIME generation | Completed |
| SMTP integration | Completed |
| MailHog testing | Completed |
| Background notifications | Completed |
| Panic recovery | Completed |
| Graceful shutdown | Completed |
| Retry and backoff | Completed |
| Duplicate prevention | Completed |
| In-memory outbox package | Completed |
| Outbox worker integration | Pending |
| Restaurant notification template | Pending |
| Database-backed outbox | Future improvement |

---

## 9. Next Implementation

The next task is to connect the in-memory outbox to the application.

Planned changes:

1. Add the outbox to the application structure.
2. Start a background worker.
3. Change order creation to enqueue notifications.
4. Process pending notifications using the existing retry mechanism.
5. Mark notifications sent only after successful delivery.
6. Preserve failed notifications for later attempts.
7. Add worker lifecycle and integration tests.

The future database-backed implementation will make pending notifications survive application restarts.

---

## Key Learning

The most important architectural lesson from Day 65 is that creating an order and delivering its notification are separate responsibilities.

The order should succeed independently of email delivery. Notifications should be processed asynchronously, retried when appropriate, and tracked so that temporary failures do not silently discard them.