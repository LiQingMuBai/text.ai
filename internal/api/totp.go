package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/service"
)

// Authenticator (TOTP) enrolment for company console accounts. An operator
// binds a device from their own account; an administrator may clear it when a
// device is lost.

type totpEnableRequest struct {
	Secret string `json:"secret"`
	Code   string `json:"code"`
}

// handleTOTPBegin mints a provisioning secret and its QR image for the
// signed-in account. Nothing is stored yet.
func (a *API) handleTOTPBegin(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	enrollment, err := a.svc.BeginTOTP(r.Context(), agent.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "totp_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, enrollment)
}

// handleTOTPEnable confirms a pending secret with a live code and stores it.
func (a *API) handleTOTPEnable(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	var req totpEnableRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if err := a.svc.EnableTOTP(r.Context(), agent, req.Secret, req.Code); err != nil {
		if errors.Is(err, service.ErrTOTP) {
			writeError(w, http.StatusBadRequest, "invalid_totp", "verification code is invalid")
			return
		}
		writeError(w, http.StatusConflict, "totp_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleTOTPDisable unbinds the signed-in account after it re-proves its
// password.
func (a *API) handleTOTPDisable(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	var req passwordRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if err := a.svc.DisableTOTP(r.Context(), agent, req.Password); err != nil {
		writeError(w, http.StatusConflict, "totp_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleResetAgentTOTP lets an administrator clear an operator's authenticator
// when the device is lost, returning that account to the arithmetic captcha.
func (a *API) handleResetAgentTOTP(w http.ResponseWriter, r *http.Request, actor model.Agent) {
	if err := a.svc.ResetAgentTOTP(r.Context(), actor, r.PathValue("id")); err != nil {
		writeError(w, http.StatusConflict, "totp_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
