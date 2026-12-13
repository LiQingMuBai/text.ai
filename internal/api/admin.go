package api

import (
	"encoding/json"
	"net/http"

	"github.com/masion/textai/internal/model"
)

// Administrator endpoints for managing operator accounts and reading the audit
// trail.

type agentAdminView struct {
	model.Agent
	Connected bool `json:"connected"`
	OpenCount int  `json:"openCount"`
}

func (a *API) handleListAgents(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	agents, err := a.svc.Store().Agents(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query_failed", err.Error())
		return
	}
	load, err := a.svc.Store().OpenLoadPerAgent(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query_failed", err.Error())
		return
	}
	out := make([]agentAdminView, 0, len(agents))
	for _, agent := range agents {
		out = append(out, agentAdminView{
			Agent:     agent,
			Connected: a.svc.Hub().IsAgentOnline(agent.ID),
			OpenCount: load[agent.ID],
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"agents": out})
}

type updateAgentRequest struct {
	DisplayName   string `json:"displayName"`
	Role          string `json:"role"`
	MaxConcurrent int    `json:"maxConcurrent"`
}

func (a *API) handleUpdateAgent(w http.ResponseWriter, r *http.Request, actor model.Agent) {
	var req updateAgentRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	agent, err := a.svc.UpdateAgent(r.Context(), actor, r.PathValue("id"), req.DisplayName, req.Role, req.MaxConcurrent)
	if err != nil {
		writeError(w, http.StatusConflict, "update_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, agent)
}

type passwordRequest struct {
	Password string `json:"password"`
}

func (a *API) handleResetAgentPassword(w http.ResponseWriter, r *http.Request, actor model.Agent) {
	var req passwordRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if err := a.svc.ResetAgentPassword(r.Context(), actor, r.PathValue("id"), req.Password); err != nil {
		writeError(w, http.StatusConflict, "password_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) handleDeleteAgent(w http.ResponseWriter, r *http.Request, actor model.Agent) {
	if err := a.svc.DeleteAgent(r.Context(), actor, r.PathValue("id")); err != nil {
		writeError(w, http.StatusConflict, "delete_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (a *API) handleAuditLog(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	entries, err := a.svc.AuditEntries(r.Context(), parseInt(r.URL.Query().Get("limit"), 100))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query_failed", err.Error())
		return
	}
	if entries == nil {
		entries = []model.AuditEntry{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}
