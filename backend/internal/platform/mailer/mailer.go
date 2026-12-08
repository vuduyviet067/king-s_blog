// Package mailer abstracts outgoing email (contact notifications, order confirmations).
// The SMTP adapter is added in Phase 2.
package mailer

import "context"

// Message is a single email.
type Message struct {
	To       []string
	Subject  string
	TextBody string
	HTMLBody string
	ReplyTo  string
}

// Mailer sends email.
type Mailer interface {
	Send(ctx context.Context, m Message) error
}
