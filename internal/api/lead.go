package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/ratelimit"
	"github.com/masion/textai/internal/service"
	"github.com/masion/textai/internal/store"
)

// Lead handlers. Capture is a public endpoint the visitor widget posts to;
// listing, reading and updating are open to any authenticated agent (a shared
// pipeline); deleting and reconfiguring are restricted to administrators.

// leadCaptureRequest is the public submission payload. VisitorID is only used
// as a fallback: a valid visitor token overrides it, so one visitor cannot
// attribute a lead to another.
type leadCaptureRequest struct {
	SiteKey        string            `json:"siteKey"`
	Token          string            `json:"token"`
	VisitorID      string            `json:"visitorId"`
	ConversationID string            `json:"conversationId"`
	Name           string            `json:"name"`
	Email          string            `json:"email"`
	Phone          string            `json:"phone"`
	Company        string            `json:"company"`
	Message        string            `json:"message"`
	Fields         map[string]string `json:"fields"`
	Source         map[string]string `json:"source"`
}

// handleCaptureLead records a prospect from the widget's pre-chat form. It is
// rate-limited per client IP because it is publicly reachable; the widget only
// calls it once per visit, so a small budget is plenty.
func (a *API) handleCaptureLead(w http.ResponseWriter, r *http.Request) {
	if !a.leadLimiter.Allow(ratelimit.ClientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "rate_limited", "too many submissions, please try again later")
		return
	}
	var req leadCaptureRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}

	siteKey := strings.TrimSpace(req.SiteKey)
	if siteKey == "" {
		siteKey = a.cfg.DefaultSiteKey
	}
	// Capture honours the site switch: the widget hides the form when it is
	// off, and the server refuses the submission too so nothing slips past a
	// hand-written request.
	if !a.svc.LeadConfig(r.Context(), siteKey).Enabled {
		writeError(w, http.StatusForbidden, "lead_capture_disabled", "lead capture is switched off for this site")
		return
	}
	visitorID := strings.TrimSpace(req.VisitorID)
	if raw := strings.TrimSpace(req.Token); raw != "" {
		if claims, err := a.tokens.Parse(raw); err == nil && claims.Role == model.RoleVisitor {
			visitorID = claims.Subject
		}
	}

	_, err := a.svc.CaptureLead(r.Context(), service.CaptureLeadInput{
		SiteKey:        siteKey,
		VisitorID:      visitorID,
		ConversationID: strings.TrimSpace(req.ConversationID),
		Channel:        model.ChannelWeb,
		Name:           req.Name,
		Email:          req.Email,
		Phone:          req.Phone,
		Company:        req.Company,
		Message:        req.Message,
		Fields:         req.Fields,
		Source:         req.Source,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, "capture_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) handleListLeads(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	q := r.URL.Query()
	filter := model.LeadFilter{
		Grade:  strings.TrimSpace(q.Get("grade")),
		Status: strings.TrimSpace(q.Get("status")),
		Search: strings.TrimSpace(q.Get("q")),
		Limit:  parseInt(q.Get("limit"), 200),
	}
	if q.Get("mine") == "true" {
		filter.OwnerID = agent.ID
	} else if v := q.Get("owner"); v != "" {
		filter.OwnerID = v
	}
	leads, err := a.svc.Leads(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query_failed", err.Error())
		return
	}
	if leads == nil {
		leads = []model.Lead{}
	}
	resp := map[string]any{"leads": leads}
	if q.Get("counts") == "true" {
		if stats, err := a.svc.LeadStats(r.Context()); err == nil {
			resp["counts"] = stats.ByStatus
			resp["grades"] = stats.ByGrade
			resp["total"] = stats.Total
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (a *API) handleLeadDetail(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	detail, err := a.svc.LeadDetail(r.Context(), r.PathValue("id"))
	if err != nil {
		if err == store.ErrNotFound {
			writeError(w, http.StatusNotFound, "not_found", "lead does not exist")
			return
		}
		writeError(w, http.StatusInternalServerError, "query_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

// leadUpdateRequest uses pointers so an omitted field is left untouched and an
// explicit empty string still clears it.
type leadUpdateRequest struct {
	Status  *string `json:"status"`
	Grade   *string `json:"grade"`
	OwnerID *string `json:"ownerId"`
}

func (a *API) handleUpdateLead(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	var req leadUpdateRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	lead, err := a.svc.UpdateLead(r.Context(), agent, r.PathValue("id"),
		service.LeadPatch{Status: req.Status, Grade: req.Grade, OwnerID: req.OwnerID})
	if err != nil {
		if err == store.ErrNotFound {
			writeError(w, http.StatusNotFound, "not_found", "lead does not exist")
			return
		}
		writeError(w, http.StatusBadRequest, "update_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, lead)
}

func (a *API) handleDeleteLead(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	if err := a.svc.DeleteLead(r.Context(), agent, r.PathValue("id")); err != nil {
		if err == store.ErrNotFound {
			writeError(w, http.StatusNotFound, "not_found", "lead does not exist")
			return
		}
		writeError(w, http.StatusConflict, "delete_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// handleGetLeadConfig returns a site's capture and qualification configuration
// for the console editor.
func (a *API) handleGetLeadConfig(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	siteKey := strings.TrimSpace(r.URL.Query().Get("siteKey"))
	writeJSON(w, http.StatusOK, a.svc.LeadConfig(r.Context(), siteKey))
}

// leadConfigRequest carries the edited configuration together with the site it
// belongs to.
type leadConfigRequest struct {
	model.LeadConfig
	SiteKey string `json:"siteKey"`
}

func (a *API) handleSaveLeadConfig(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	var req leadConfigRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	cfg, err := a.svc.SaveLeadConfig(r.Context(), agent, strings.TrimSpace(req.SiteKey), req.LeadConfig)
	if err != nil {
		writeError(w, http.StatusBadRequest, "save_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

// leadForm is the subset of the lead configuration the public widget needs: it
// never exposes the scoring rules or thresholds.
type leadForm struct {
	Enabled bool              `json:"enabled"`
	Title   string            `json:"title"`
	Intro   string            `json:"intro"`
	Fields  []model.LeadField `json:"fields"`
}

// publicLeadForm strips a configuration down to what the widget renders: only
// the enabled fields, no rules and no thresholds.
func publicLeadForm(cfg model.LeadConfig) leadForm {
	fields := make([]model.LeadField, 0, len(cfg.Fields))
	for _, f := range cfg.Fields {
		if f.Enabled {
			fields = append(fields, f)
		}
	}
	return leadForm{Enabled: cfg.Enabled, Title: cfg.Title, Intro: cfg.Intro, Fields: fields}
}

// withLeadForm attaches the public capture form to a widget-config response so
// the widget can render the pre-chat form alongside its other settings.
func (a *API) withLeadForm(r *http.Request, cfg WidgetConfig) map[string]any {
	raw, _ := json.Marshal(cfg)
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	out["lead"] = publicLeadForm(a.svc.LeadConfig(r.Context(), cfg.Site))
	return out
}
