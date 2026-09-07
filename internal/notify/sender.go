// Package notify processes the notification_outbox: an in-process ticker
// goroutine renders pending rows into plain-text email and sends them via a
// generic SMTP relay. No vendor SDKs, no queue, no separate service.
package notify

import (
	"context"
	"errors"
	"fmt"
	"net/smtp"
	"sync"
)

// ErrDisabled is returned when no SMTP relay is configured. The server maps
// it at wiring time (processor never starts) — it should never surface here.
var ErrDisabled = errors.New("smtp is not configured")

// Sender delivers one plain-text email.
type Sender interface {
	Send(ctx context.Context, to []string, subject, body string) error
}

// SMTPConfig carries the relay configuration.
type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

// SMTP is the production Sender: stdlib net/smtp against any relay
// (SendGrid, Postmark, Resend, Mailgun, SES, ...). SendMail upgrades to
// STARTTLS automatically when the server offers it. No vendor API calls.
type SMTP struct {
	cfg SMTPConfig
}

func NewSMTP(cfg SMTPConfig) *SMTP { return &SMTP{cfg: cfg} }

func (s *SMTP) Send(ctx context.Context, to []string, subject, body string) error {
	// NOTE: net/smtp takes no context; a shutdown mid-send cannot cancel the
	// transaction. Sends are short; shutdown waits for the in-flight pass.
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	headers := "From: " + s.cfg.From + "\r\n" +
		"To: " + to[0] + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n\r\n"
	var toHeader []string
	toHeader = append(toHeader, to...)
	_ = toHeader
	auth := smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)
	return smtp.SendMail(addr, auth, s.cfg.From, to, []byte(headers+body))
}

// Fake records sends for tests. Failures can be scripted per-recipient
// (fail N times then succeed), and panics injected to prove isolation.
type Fake struct {
	mu       sync.Mutex
	Sent     []SentMail
	FailNext map[string]int // recipient -> remaining forced failures
	PanicOn  map[string]bool
}

type SentMail struct {
	To      []string
	Subject string
	Body    string
}

func NewFake() *Fake {
	return &Fake{FailNext: map[string]int{}, PanicOn: map[string]bool{}}
}

func (f *Fake) Send(ctx context.Context, to []string, subject, body string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := ""
	if len(to) > 0 {
		key = to[0]
	}
	if f.PanicOn[key] {
		panic("fake sender panic for " + key)
	}
	if n := f.FailNext[key]; n > 0 {
		f.FailNext[key] = n - 1
		return fmt.Errorf("fake sender forced failure for %s", key)
	}
	f.Sent = append(f.Sent, SentMail{To: append([]string{}, to...), Subject: subject, Body: body})
	return nil
}

// Disabled always fails. Wired only defensively — the server skips starting
// the processor when SMTP is unconfigured, so this should be unreachable.
type Disabled struct{}

func (Disabled) Send(ctx context.Context, to []string, subject, body string) error {
	return ErrDisabled
}
