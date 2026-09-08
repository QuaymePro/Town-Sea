package notify

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/townandsea/townandsea/internal/db"
)

// Defaults: 45s ticker (middle of the suggested 30-60), 50-row batches, and
// 3 attempts before a row is permanently failed. The ticker interval IS the
// backoff — no curves, no dead-letter machinery.
const (
	DefaultInterval    = 45 * time.Second
	DefaultBatchSize   = 50
	DefaultMaxAttempts = 3
)

// Processor polls pending outbox rows and sends them. Single-instance
// in-process goroutine; no queue, no Redis, no separate deployable.
type Processor struct {
	q           *db.Queries
	sender      Sender
	interval    time.Duration
	batch       int32
	maxAttempts int32
	appBaseURL  string
	log         *slog.Logger

	mu      sync.Mutex
	cancel  context.CancelFunc
	stopped chan struct{}
}

// NewProcessor builds a Processor with defaults (interval/batch/attempts
// overridable for tests via the exported fields pattern below).
func NewProcessor(q *db.Queries, sender Sender, appBaseURL string, logger *slog.Logger) *Processor {
	if logger == nil {
		logger = slog.Default()
	}
	return &Processor{
		q: q, sender: sender,
		interval: DefaultInterval, batch: DefaultBatchSize, maxAttempts: DefaultMaxAttempts,
		appBaseURL: appBaseURL, log: logger,
		stopped: make(chan struct{}),
	}
}

// SetTestTimings overrides interval/batch/attempts (tests only).
func (p *Processor) SetTestTimings(interval time.Duration, batch, maxAttempts int32) {
	p.interval = interval
	p.batch = batch
	p.maxAttempts = maxAttempts
}

// Start launches the ticker loop. Safe to call once; respects ctx via the
// server shutdown path calling Stop.
func (p *Processor) Start(ctx context.Context) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(ctx)
	p.cancel = cancel
	p.stopped = make(chan struct{})
	go p.loop(ctx)
}

// Stop halts the ticker. In-flight sends are short; Stop waits for the
// current pass to finish (bounded by batch size × SMTP latency).
func (p *Processor) Stop() {
	p.mu.Lock()
	cancel := p.cancel
	stopped := p.stopped
	p.mu.Unlock()
	if cancel == nil {
		return
	}
	cancel()
	<-stopped
}

func (p *Processor) loop(ctx context.Context) {
	defer close(p.stopped)
	t := time.NewTicker(p.interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			p.processOnce(ctx)
		}
	}
}

// processOnce handles one batch. A panic in any row is isolated by
// processRow's recover — the loop always continues to the next tick.
func (p *Processor) processOnce(ctx context.Context) {
	rows, err := p.q.ListPendingOutbox(ctx, p.batch)
	if err != nil {
		p.log.Error("notify: list pending", "error", err.Error())
		return
	}
	for _, row := range rows {
		p.processRow(ctx, row)
	}
}

// processRow claims, sends, and settles exactly one row.
func (p *Processor) processRow(ctx context.Context, row db.NotificationOutbox) {
	claimed, err := p.q.ClaimOutboxEntry(ctx, row.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			return // lost a race with another pass; someone else has it
		}
		p.log.Error("notify: claim failed", "row_id", row.ID.String(), "error", err.Error())
		return
	}
	// Isolation: a panicking send must not kill the loop or the server.
	defer func() {
		if r := recover(); r != nil {
			p.log.Error("notify: panic isolated", "row_id", row.ID.String(), "panic", r)
			p.settle(ctx, claimed, false)
		}
	}()
	if err := p.sendClaimed(ctx, claimed); err != nil {
		p.log.Error("notify: send failed", "row_id", row.ID.String(), "error", err.Error())
		p.settle(ctx, claimed, false)
		return
	}
	p.settle(ctx, claimed, true)
}

// settle moves a claimed row to sent, or back to pending / failed.
// attempts was already incremented by the claim: >= max → failed forever
// (never re-picked — ListPendingOutbox only sees pending), else pending
// for a later pass (the ticker interval is the backoff).
func (p *Processor) settle(ctx context.Context, claimed db.NotificationOutbox, ok bool) {
	if ok {
		if err := p.q.MarkOutboxSent(ctx, claimed.ID); err != nil {
			p.log.Error("notify: mark sent failed", "row_id", claimed.ID.String(), "error", err.Error())
		}
		return
	}
	if claimed.Attempts >= p.maxAttempts {
		if err := p.q.MarkOutboxFailed(ctx, claimed.ID); err != nil {
			p.log.Error("notify: mark failed failed", "row_id", claimed.ID.String(), "error", err.Error())
		}
		return
	}
	if err := p.q.RequeueOutboxEntry(ctx, claimed.ID); err != nil {
		p.log.Error("notify: requeue failed", "row_id", claimed.ID.String(), "error", err.Error())
	}
}

// sendClaimed resolves recipient + content and sends one email.
func (p *Processor) sendClaimed(ctx context.Context, claimed db.NotificationOutbox) error {
	agent, err := p.q.GetUserByID(ctx, claimed.RecipientUserID)
	if err != nil {
		return err
	}
	ids := PayloadIDs(claimed.Payload)
	var lead db.Lead
	if idStr := ids["lead_id"]; idStr != "" {
		if lid, perr := uuid.Parse(idStr); perr == nil {
			lead, err = p.q.GetLeadByID(ctx, lid)
			if err != nil {
				return err
			}
		}
	}
	if lead.ID == uuid.Nil {
		return errMissingLead
	}
	var prop *db.Property
	if idStr := ids["property_id"]; idStr != "" {
		if pid, perr := uuid.Parse(idStr); perr == nil {
			if pr, gerr := p.q.GetPropertyByID(ctx, pid); gerr == nil {
				prop = &pr
			}
		}
	}
	var inq *db.Inquiry
	if idStr := ids["inquiry_id"]; idStr != "" {
		if iid, perr := uuid.Parse(idStr); perr == nil {
			if ir, gerr := p.q.GetInquiryByID(ctx, iid); gerr == nil {
				inq = &ir
			}
		}
	}
	subject, body, err := Render(p.appBaseURL, claimed.EventType, lead, prop, inq)
	if err != nil {
		return err
	}
	return p.sender.Send(ctx, []string{agent.Email}, subject, body)
}

var errMissingLead = errors.New("lead not found for outbox row")
