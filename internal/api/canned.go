package api

import (
	"encoding/json"
	"net/http"

	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/store"
)

// Canned reply handlers. Any authenticated agent may list templates (the
// composer picker needs them); only administrators may create, update or
// delete them.

type cannedReplyRequest struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	Keywords string `json:"keywords"`
}

func (a *API) handleListCannedReplies(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	replies, err := a.svc.CannedReplies(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query_failed", err.Error())
		return
	}
	if replies == nil {
		replies = []model.CannedReply{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"replies": replies})
}

func (a *API) handleCreateCannedReply(w http.ResponseWriter, r *http.Request, actor model.Agent) {
	var req cannedReplyRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	reply, err := a.svc.CreateCannedReply(r.Context(), actor, req.Title, req.Content, req.Keywords)
	if err != nil {
		writeError(w, http.StatusBadRequest, "create_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, reply)
}

func (a *API) handleUpdateCannedReply(w http.ResponseWriter, r *http.Request, actor model.Agent) {
	var req cannedReplyRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	reply, err := a.svc.UpdateCannedReply(r.Context(), actor, r.PathValue("id"), req.Title, req.Content, req.Keywords)
	if err != nil {
		if err == store.ErrNotFound {
			writeError(w, http.StatusNotFound, "not_found", "canned reply does not exist")
			return
		}
		writeError(w, http.StatusBadRequest, "update_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, reply)
}

func (a *API) handleDeleteCannedReply(w http.ResponseWriter, r *http.Request, actor model.Agent) {
	if err := a.svc.DeleteCannedReply(r.Context(), actor, r.PathValue("id")); err != nil {
		if err == store.ErrNotFound {
			writeError(w, http.StatusNotFound, "not_found", "canned reply does not exist")
			return
		}
		writeError(w, http.StatusConflict, "delete_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
