// Package admin provides admin-only API handlers (Stage-11C).
package admin

import (
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/townandsea/townandsea/internal/auth"
	"github.com/townandsea/townandsea/internal/config"
	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/observe"
)

// Handler serves admin-only endpoints.
type Handler struct {
	q   *db.Queries
	cfg *config.Config
}

func NewHandler(q *db.Queries) *Handler {
	return &Handler{q: q}
}

// SetConfig injects application config for system info display.
func (h *Handler) SetConfig(cfg *config.Config) {
	h.cfg = cfg
}

// --- Response types ---

type userResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	Deactivated bool   `json:"deactivated"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func toUserResponse(u db.ListUsersRow) userResponse {
	return userResponse{
		ID:          u.ID.String(),
		Email:       u.Email,
		Name:        u.Name,
		Role:        u.Role,
		Deactivated: u.DeactivatedAt.Valid,
		CreatedAt:   u.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   u.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

type agentResponse struct {
	ID             string `json:"id"`
	Email          string `json:"email"`
	Name           string `json:"name"`
	Deactivated    bool   `json:"deactivated"`
	ActiveCount    int32  `json:"active_count"`
	PublishedCount int32  `json:"published_count"`
	JoinedAt       string `json:"joined_at"`
}

func toAgentResponse(a db.ListAgentsWithCountsRow) agentResponse {
	return agentResponse{
		ID:             a.ID.String(),
		Email:          a.Email,
		Name:           a.Name,
		Deactivated:    a.DeactivatedAt.Valid,
		ActiveCount:    a.ActiveCount,
		PublishedCount: a.PublishedCount,
		JoinedAt:       a.CreatedAt.Format("2006-01-02"),
	}
}

type statsResponse struct {
	AdminCount          int32 `json:"admin_count"`
	AgentCount          int32 `json:"agent_count"`
	ClientCount         int32 `json:"client_count"`
	DeactivatedCount    int32 `json:"deactivated_count"`
	TotalProperties     int32 `json:"total_properties"`
	PublishedProperties int32 `json:"published_properties"`
	DraftProperties     int32 `json:"draft_properties"`
	ArchivedProperties  int32 `json:"archived_properties"`
	TotalLeads          int32 `json:"total_leads"`
	NewLeads            int32 `json:"new_leads"`
	ContactedLeads      int32 `json:"contacted_leads"`
	QualifiedLeads      int32 `json:"qualified_leads"`
	ClosedLeads         int32 `json:"closed_leads"`
	Leads24h            int32 `json:"leads_24h"`
	Properties24h       int32 `json:"properties_24h"`
	Users24h            int32 `json:"users_24h"`
}

// ListUsers GET /api/v1/admin/users — admin-only.
func (h *Handler) ListUsers(c echo.Context) error {
	limit := int32(50)
	offset := int32(0)
	if v := c.QueryParam("limit"); v != "" {
		if n, err := parseInt32(v); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	if v := c.QueryParam("offset"); v != "" {
		if n, err := parseInt32(v); err == nil && n >= 0 {
			offset = n
		}
	}

	rows, err := h.q.ListUsers(c.Request().Context(), db.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to list users", err)
	}

	// Client-side search/filter applied in the frontend.
	users := make([]userResponse, len(rows))
	for i, u := range rows {
		users[i] = toUserResponse(u)
	}

	slog.Debug("admin: listed users", "count", len(users))
	return c.JSON(http.StatusOK, map[string]any{
		"users":  users,
		"limit":  limit,
		"offset": offset,
	})
}

// ListAgents GET /api/v1/agents — admin-only.
func (h *Handler) ListAgents(c echo.Context) error {
	limit := int32(50)
	offset := int32(0)
	if v := c.QueryParam("limit"); v != "" {
		if n, err := parseInt32(v); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	if v := c.QueryParam("offset"); v != "" {
		if n, err := parseInt32(v); err == nil && n >= 0 {
			offset = n
		}
	}

	rows, err := h.q.ListAgentsWithCounts(c.Request().Context(), db.ListAgentsWithCountsParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to list agents", err)
	}

	agents := make([]agentResponse, len(rows))
	for i, a := range rows {
		agents[i] = toAgentResponse(a)
	}

	slog.Debug("admin: listed agents", "count", len(agents))
	return c.JSON(http.StatusOK, map[string]any{
		"agents": agents,
		"limit":  limit,
		"offset": offset,
	})
}

// GetStats GET /api/v1/admin/stats — admin-only.
func (h *Handler) GetStats(c echo.Context) error {
	stats, err := h.q.GetAdminStats(c.Request().Context())
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to load stats", err)
	}

	slog.Debug("admin: stats loaded")
	return c.JSON(http.StatusOK, statsResponse{
		AdminCount:          stats.AdminCount,
		AgentCount:          stats.AgentCount,
		ClientCount:         stats.ClientCount,
		DeactivatedCount:    stats.DeactivatedCount,
		TotalProperties:     stats.TotalProperties,
		PublishedProperties: stats.PublishedProperties,
		DraftProperties:     stats.DraftProperties,
		ArchivedProperties:  stats.ArchivedProperties,
		TotalLeads:          stats.TotalLeads,
		NewLeads:            stats.NewLeads,
		ContactedLeads:      stats.ContactedLeads,
		QualifiedLeads:      stats.QualifiedLeads,
		ClosedLeads:         stats.ClosedLeads,
		Leads24h:            stats.Leads24h,
		Properties24h:       stats.Properties24h,
		Users24h:            stats.Users24h,
	})
}

// --- System info ---

type systemInfoResponse struct {
	SMTPConfigured    bool   `json:"smtp_configured"`
	SMTPHost          string `json:"smtp_host"`
	StorageConfigured bool   `json:"storage_configured"`
	StorageBucket     string `json:"storage_bucket"`
	SentryConfigured  bool   `json:"sentry_configured"`
	AlertInterval     string `json:"alert_interval"`
	NotifyInterval    string `json:"notify_interval"`
	Environment       string `json:"environment"`
	MigrationVersion  string `json:"migration_version"`
}

// GetSystemInfo GET /api/v1/admin/system — admin-only, read-only.
func (h *Handler) GetSystemInfo(c echo.Context) error {
	// Migration version (latest applied)
	migrationVersion := "unknown"
	if versions, err := h.q.ListSchemaVersions(c.Request().Context()); err == nil && len(versions) > 0 {
		last := versions[len(versions)-1]
		migrationVersion = last.Version
	}

	resp := systemInfoResponse{
		SMTPConfigured:    h.cfg != nil && h.cfg.SMTPHost != "",
		StorageConfigured: h.cfg != nil && h.cfg.StorageBucket != "",
		SentryConfigured:  os.Getenv("SENTRY_DSN") != "",
		AlertInterval:     "15m",
		Environment:       "development",
		MigrationVersion:  migrationVersion,
	}
	if h.cfg != nil {
		if h.cfg.SMTPHost != "" {
			resp.SMTPHost = maskHost(h.cfg.SMTPHost)
		}
		if h.cfg.StorageBucket != "" {
			resp.StorageBucket = maskBucket(h.cfg.StorageBucket)
		}
		resp.AlertInterval = h.cfg.AlertInterval.String()
		resp.Environment = h.cfg.Environment
	}

	slog.Debug("admin: system info loaded")
	return c.JSON(http.StatusOK, resp)
}

func maskHost(host string) string {
	if len(host) <= 4 {
		return "****"
	}
	return host[:2] + "****" + host[len(host)-2:]
}

func maskBucket(bucket string) string {
	if len(bucket) <= 4 {
		return "****"
	}
	return bucket[:2] + "****"
}

// ChangeUserRole PATCH /api/v1/admin/users/:id/role — admin-only.
func (h *Handler) ChangeUserRole(c echo.Context) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid user ID", err)
	}

	var req struct {
		Role string `json:"role"`
	}
	if err := c.Bind(&req); err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid request body", err)
	}
	req.Role = strings.TrimSpace(strings.ToLower(req.Role))

	if req.Role != "admin" && req.Role != "agent" && req.Role != "client" {
		return observe.RespondError(c, http.StatusBadRequest, "role must be one of: admin, agent, client", nil)
	}

	// Guard: admin cannot demote themselves.
	me := auth.CurrentUser(c)
	if me != nil && me.ID == idStr {
		return observe.RespondError(c, http.StatusBadRequest, "you cannot change your own role", nil)
	}

	row, err := h.q.UpdateUserRole(c.Request().Context(), db.UpdateUserRoleParams{
		ID:   id,
		Role: req.Role,
	})
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to update role", err)
	}

	slog.Debug("admin: changed user role", "user_id", idStr, "new_role", req.Role)
	return c.JSON(http.StatusOK, userResponse{
		ID:          row.ID.String(),
		Email:       row.Email,
		Name:        row.Name,
		Role:        row.Role,
		Deactivated: row.DeactivatedAt.Valid,
		CreatedAt:   row.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   row.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

// DeactivateUser POST /api/v1/admin/users/:id/deactivate — admin-only.
func (h *Handler) DeactivateUser(c echo.Context) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid user ID", err)
	}

	// Guard: admin cannot deactivate themselves.
	me := auth.CurrentUser(c)
	if me != nil && me.ID == idStr {
		return observe.RespondError(c, http.StatusBadRequest, "you cannot deactivate yourself", nil)
	}

	row, err := h.q.DeactivateUser(c.Request().Context(), id)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to deactivate user", err)
	}

	slog.Debug("admin: deactivated user", "user_id", idStr)
	return c.JSON(http.StatusOK, userResponse{
		ID:          row.ID.String(),
		Email:       row.Email,
		Name:        row.Name,
		Role:        row.Role,
		Deactivated: row.DeactivatedAt.Valid,
		CreatedAt:   row.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   row.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

// DeleteUser DELETE /api/v1/admin/users/:id — admin-only. Hard delete.
// Intended for E2E test cleanup only; production uses deactivate.
func (h *Handler) DeleteUser(c echo.Context) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid user ID", err)
	}

	// Guard: admin cannot delete themselves.
	me := auth.CurrentUser(c)
	if me != nil && me.ID == idStr {
		return observe.RespondError(c, http.StatusBadRequest, "you cannot delete yourself", nil)
	}

	if err := h.q.DeleteUser(c.Request().Context(), id); err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to delete user", err)
	}

	slog.Debug("admin: deleted user", "user_id", idStr)
	return c.JSON(http.StatusOK, map[string]string{"deleted": idStr})
}

// ReactivateUser POST /api/v1/admin/users/:id/reactivate — admin-only.
func (h *Handler) ReactivateUser(c echo.Context) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid user ID", err)
	}

	row, err := h.q.ReactivateUser(c.Request().Context(), id)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to reactivate user", err)
	}

	slog.Debug("admin: reactivated user", "user_id", idStr)
	return c.JSON(http.StatusOK, userResponse{
		ID:          row.ID.String(),
		Email:       row.Email,
		Name:        row.Name,
		Role:        row.Role,
		Deactivated: row.DeactivatedAt.Valid,
		CreatedAt:   row.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   row.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

func parseInt32(s string) (int32, error) {
	var n int32
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, errInvalidInt
		}
		n = n*10 + int32(c-'0')
		if n > 200 {
			return 0, errInvalidInt
		}
	}
	return n, nil
}

var errInvalidInt = &strconvError{}

type strconvError struct{}

func (e *strconvError) Error() string { return "invalid integer" }
