package property

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/notify"
)

// Alert tunables. The ticker interval IS the backoff (same philosophy as
// Stage-07: no curves, no dead-letter machinery).
const (
	// DefaultAlertInterval matches the locked 15 minutes.
	DefaultAlertInterval = 15 * time.Minute
	// AlertFetchLimit bounds the per-search fetch for new-match detection.
	AlertFetchLimit = 100
	// alertMatchCap caps new matches kept per search (Section C).
	alertMatchCap = 10
	// alertDigestCap caps properties rendered per search inside one digest
	// email (Section D: up to 5 with thumbnail/placeholder).
	alertDigestCap = 5
)

// AlertProcessor polls active saved searches and sends one digest email per
// user with new matches. Separate goroutine from notify.Processor (no shared
// state); same lifecycle pattern (Start/Stop, per-unit recover isolation).
type AlertProcessor struct {
	q        *db.Queries
	ph       *Handler
	sender   notify.Sender
	interval time.Duration
	baseURL  string
	log      *slog.Logger

	mu      sync.Mutex
	cancel  context.CancelFunc
	stopped chan struct{}
}

// NewAlertProcessor builds the processor. ph supplies search execution with
// real storage (cover thumbnails in emails); sender delivers digests.
func NewAlertProcessor(q *db.Queries, ph *Handler, sender notify.Sender, baseURL string, logger *slog.Logger, interval time.Duration) *AlertProcessor {
	if logger == nil {
		logger = slog.Default()
	}
	if interval <= 0 {
		interval = DefaultAlertInterval
	}
	return &AlertProcessor{
		q: q, ph: ph, sender: sender,
		interval: interval, baseURL: strings.TrimSuffix(baseURL, "/"), log: logger,
		stopped: make(chan struct{}),
	}
}

// SetTestInterval overrides the tick (tests only).
func (p *AlertProcessor) SetTestInterval(d time.Duration) {
	if d > 0 {
		p.interval = d
	}
}

// Start launches the ticker loop. Safe to call once.
func (p *AlertProcessor) Start(ctx context.Context) {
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

// Stop halts the ticker and waits for the in-flight pass.
func (p *AlertProcessor) Stop() {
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

func (p *AlertProcessor) loop(ctx context.Context) {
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

type digestSearch struct {
	saved db.SavedSearch
	props []propertyResponse
}

// processOnce checks every active saved search and emails per-user digests.
// A panicking search is isolated: logged, skipped, others continue.
func (p *AlertProcessor) processOnce(ctx context.Context) {
	p.log.Info("alerts: checking saved searches")

	searches, err := p.q.ListActiveSavedSearches(ctx)
	if err != nil {
		p.log.Error("alerts: list active", "error", err.Error())
		return
	}
	p.log.Info("alerts: found active searches", "count", len(searches))

	byUser := map[uuid.UUID][]digestSearch{}
	// userMeta avoids extra user lookups during grouping.
	for _, s := range searches {
		func() {
			defer func() {
				if r := recover(); r != nil {
					p.log.Error("alerts: panic isolated", "saved_search_id", s.ID.String(), "panic", r)
				}
			}()
			matches, err := p.ph.matchesSince(ctx, s, AlertFetchLimit)
			if err != nil {
				p.log.Error("alerts: search failed", "saved_search_id", s.ID.String(), "error", err.Error())
				return
			}
			if len(matches) == 0 {
				return // baseline untouched: nothing new, nothing to record
			}
			if len(matches) > alertMatchCap {
				matches = matches[:alertMatchCap]
			}
			byUser[s.UserID] = append(byUser[s.UserID], digestSearch{saved: s, props: matches})
		}()
	}
	p.log.Info("alerts: found matches for users", "user_count", len(byUser))

	for userID, items := range byUser {
		p.sendDigest(ctx, userID, items)
	}
}

// sendDigest delivers one digest email; on success ONLY, advances every
// included search's baseline. Failed sends leave baselines untouched, so the
// next pass re-checks (leans under-send on crash mid-batch: a crash after
// send but before touch re-sends next pass — same accepted tradeoff as
// Stage-07, documented).
func (p *AlertProcessor) sendDigest(ctx context.Context, userID uuid.UUID, items []digestSearch) {
	p.log.Info("alerts: sending digest", "user_id", userID.String(), "search_count", len(items))

	user, err := p.q.GetUserByID(ctx, userID)
	if err != nil {
		p.log.Error("alerts: user lookup failed", "user_id", userID.String(), "error", err.Error())
		return
	}
	subject, text, html := buildDigest(p.baseURL, user.Name, items)
	sender, ok := p.sender.(notify.HTMLSender)
	if !ok {
		p.log.Error("alerts: sender cannot send HTML, skipping digest", "user_id", userID.String())
		return
	}
	if err := sender.SendHTML(ctx, []string{user.Email}, subject, text, html); err != nil {
		p.log.Error("alerts: digest send failed", "user_id", userID.String(), "error", err.Error())
		return
	}
	for _, it := range items {
		if err := p.q.TouchSavedSearchAlert(ctx, it.saved.ID); err != nil {
			p.log.Error("alerts: touch baseline failed", "saved_search_id", it.saved.ID.String(), "error", err.Error())
		}
	}

	p.log.Info("alerts: digest sent successfully", "user_id", userID.String())
}

// buildDigest renders subject + plain-text + HTML for one user's digest.
func buildDigest(baseURL, userName string, items []digestSearch) (subject, text, html string) {
	subject = "New properties match your saved searches"
	var t, h strings.Builder
	fmt.Fprintf(&t, "Hello %s,\n\nNew properties have been listed that match your saved searches:\n", userName)
	fmt.Fprintf(&h, "<p>Hello %s,</p><p>New properties have been listed that match your saved searches:</p>", esc(userName))
	for _, it := range items {
		filters := map[string]string{}
		_ = json.Unmarshal(it.saved.Filters, &filters)
		summary := summarizeFilters(filters)
		fmt.Fprintf(&t, "\n--- %s ---\n%s\n", it.saved.Name, summary)
		fmt.Fprintf(&h, "<h2>%s</h2><p><i>%s</i></p><ul>", esc(it.saved.Name), esc(summary))
		props := it.props
		if len(props) > alertDigestCap {
			props = props[:alertDigestCap]
		}
		for _, p := range props {
			price := fmt.Sprintf("%s %s", p.PriceAmount, p.PriceCurrency)
			if p.DisplayPrice.Amount > 0 {
				price = fmt.Sprintf("%v %s", p.DisplayPrice.Amount, p.DisplayPrice.Currency)
			}
			loc := strings.TrimSpace(p.City + ", " + p.Country)
			link := fmt.Sprintf("%s/properties/detail?id=%s", baseURL, p.ID)
			fmt.Fprintf(&t, "- %s — %s, %s\n  %s\n", p.Title, price, loc, link)
			thumb := ""
			if p.CoverThumbnailURL != nil && *p.CoverThumbnailURL != "" {
				thumb = fmt.Sprintf(`<img src="%s" alt="" width="200" />`, esc(*p.CoverThumbnailURL))
			} else {
				// Placeholder without external dependencies: styled initial box.
				initial := "?"
				if p.Title != "" {
					initial = string([]rune(p.Title)[0:1])
				}
				thumb = fmt.Sprintf(`<div style="width:200px;height:120px;background:#eee;text-align:center;line-height:120px;font-size:48px;color:#999;">%s</div>`, esc(initial))
			}
			fmt.Fprintf(&h, `<li>%s<br/><strong>%s</strong><br/>%s, %s<br/><a href="%s">View property</a></li>`,
				thumb, esc(p.Title), esc(price), esc(loc), esc(link))
		}
		params := filtersToValues(filters)
		fmt.Fprintf(&t, "View all matching properties: %s/properties?%s\n", baseURL, params.Encode())
		fmt.Fprintf(&h, `</ul><p><a href="%s/properties?%s">View all matching properties</a></p>`,
			esc(baseURL), esc(params.Encode()))
	}
	fmt.Fprintf(&t, "\nManage your saved searches: %s/dashboard/saved-searches\n", baseURL)
	fmt.Fprintf(&h, `<p><a href="%s/dashboard/saved-searches">Manage your saved searches</a></p>`, esc(baseURL))
	return subject, t.String(), h.String()
}

func esc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
