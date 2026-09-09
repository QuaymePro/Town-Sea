// Package notify processes the notification_outbox: an in-process ticker
// goroutine renders pending rows into plain-text email and sends them via a
// generic SMTP relay. No vendor SDKs, no queue, no separate service.
package notify

import (
	"context"
	"errors"
	"fmt"
	"net/smtp"
	"strings"
	"sync"

	"github.com/google/uuid"
)

// ErrDisabled is returned when no SMTP relay is configured. The server maps
// it at wiring time (processor never starts) — it should never surface here.
var ErrDisabled = errors.New("smtp is not configured")

// Sender delivers one plain-text email.
type Sender interface {
	Send(ctx context.Context, to []string, subject, body string) error
}

// HTMLSender is implemented by senders that can deliver multipart email
// with an HTML alternative part (used by Stage-10 digest alerts).
// Separate from Sender so Stage-07 code paths are untouched.
type HTMLSender interface {
	Sender
	SendHTML(ctx context.Context, to []string, subject, textBody, htmlBody string) error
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
	return s.sendMultipart(ctx, to, subject, body, "")
}

// SendHTML delivers a multipart/alternative message (plain-text + HTML).
// Agents: thumbnails in digest emails render from absolute cover URLs;
// choose a strong primary image — it's the first thing buyers see in alerts!
func (s *SMTP) SendHTML(ctx context.Context, to []string, subject, textBody, htmlBody string) error {
	return s.sendMultipart(ctx, to, subject, textBody, htmlBody)
}

func (s *SMTP) sendMultipart(ctx context.Context, to []string, subject, textBody, htmlBody string) error {
	// NOTE: net/smtp takes no context; a shutdown mid-send cannot cancel the
	// transaction. Sends are short; shutdown waits for the in-flight pass.
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	boundary := "townandsea-" + strings.ReplaceAll(uuid.New().String(), "-", "")
	var sb strings.Builder
	fmt.Fprintf(&sb, "From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\n",
		s.cfg.From, strings.Join(to, ", "), subject)
	if htmlBody == "" {
		sb.WriteString("Content-Type: text/plain; charset=UTF-8\r\n\r\n")
		sb.WriteString(textBody)
	} else {
		fmt.Fprintf(&sb, "Content-Type: multipart/alternative; boundary=%s\r\n\r\n", boundary)
		fmt.Fprintf(&sb, "--%s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n", boundary, textBody)
		fmt.Fprintf(&sb, "--%s\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s\r\n", boundary, htmlBody)
		fmt.Fprintf(&sb, "--%s--\r\n", boundary)
	}
	auth := smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)
	return smtp.SendMail(addr, auth, s.cfg.From, to, []byte(sb.String()))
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
	HTML    string
}

func NewFake() *Fake {
	return &Fake{FailNext: map[string]int{}, PanicOn: map[string]bool{}}
}

func (f *Fake) Send(ctx context.Context, to []string, subject, body string) error {
	return f.SendHTML(ctx, to, subject, body, "")
}

// SendHTML records both parts; scripted failures/panics apply identically.
func (f *Fake) SendHTML(ctx context.Context, to []string, subject, textBody, htmlBody string) error {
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
	f.Sent = append(f.Sent, SentMail{To: append([]string{}, to...), Subject: subject, Body: textBody, HTML: htmlBody})
	return nil
}

// Disabled always fails. Wired only defensively — the server skips starting
// the processor when SMTP is unconfigured, so this should be unreachable.
type Disabled struct{}

func (Disabled) Send(ctx context.Context, to []string, subject, body string) error {
	return ErrDisabled
}

func (Disabled) SendHTML(ctx context.Context, to []string, subject, textBody, htmlBody string) error {
	return ErrDisabled
}
