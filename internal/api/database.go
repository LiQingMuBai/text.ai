package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/masion/textai/internal/model"
)

// dbUnavailableMessage is the single wording returned whenever a company's
// dedicated database is unreachable. It is deliberately free of internal
// detail (host, driver, error text) so nothing about the topology leaks.
const dbUnavailableMessage = "数据库连接异常，请稍后重试或联系管理员"

// DBConfig is the connection a company types into its own console to point at
// its dedicated database. Structured fields beat a raw DSN here: the server can
// validate each part and the form can round-trip what was saved.
type DBConfig struct {
	Driver   string `json:"driver"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Database string `json:"database"`
	User     string `json:"user"`
	Password string `json:"password"`
	SSLMode  string `json:"sslmode"`
	// Migrate selects what to do with existing data when the switch happens:
	// "none" (use the target database as it is), "schema" (create the schema)
	// or "copy" (create the schema and copy the local data across).
	Migrate string `json:"migrate"`
}

// DBConfigView is the masked status payload returned to the company console.
// The password is never echoed back.
type DBConfigView struct {
	// Enabled reports whether self-service configuration is available at all.
	// It is false unless the platform listed at least one allowed host.
	Enabled    bool   `json:"enabled"`
	Configured bool   `json:"configured"`
	Driver     string `json:"driver,omitempty"`
	Host       string `json:"host,omitempty"`
	Port       int    `json:"port,omitempty"`
	Database   string `json:"database,omitempty"`
	User       string `json:"user,omitempty"`
	SSLMode    string `json:"sslmode,omitempty"`
	// Password is always the literal mask, present so the form can show a
	// placeholder without implying the real secret is known.
	Password string `json:"password"`
	// State is one of sqlite / online / degraded / down.
	State     string `json:"state"`
	Available bool   `json:"available"`
	Message   string `json:"message,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// DBConfigurator is the tenant-scoped channel from a company console into the
// platform registry. It is bound to one company label, so a company can only
// ever read or rewrite its own record and can never reach a sibling's.
type DBConfigurator interface {
	// Status returns the masked configuration plus the live reachability.
	Status(ctx context.Context) (DBConfigView, error)
	// Test validates the allowlist and dials the candidate without persisting
	// anything or switching the running instance.
	Test(ctx context.Context, cand DBConfig) error
	// Apply validates, tests, persists and hot-swaps the company onto the
	// candidate database. mode is the migrate choice.
	Apply(ctx context.Context, cand DBConfig, mode, actor string) error
	// Clear drops the dedicated configuration and returns the company to its
	// built-in SQLite file.
	Clear(ctx context.Context, actor string) error
}

// DBHealth reports whether the company's database is currently unreachable so
// the API layer can answer with a uniform 503 instead of letting each handler
// fail slowly.
type DBHealth interface {
	IsDown() bool
}

// dbGuard short-circuits every company request with a 503 while the dedicated
// database is known to be down, so consoles and visitors get one explicit,
// localisable error instead of a per-endpoint failure. The process health
// endpoint is exempt: it reports the process, not the company database.
func (a *API) dbGuard(next http.Handler) http.Handler {
	if a.health == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/health" {
			next.ServeHTTP(w, r)
			return
		}
		if a.health.IsDown() {
			writeError(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", dbUnavailableMessage)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *API) handleDBStatus(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	if a.db == nil {
		writeError(w, http.StatusNotFound, "not_supported", "本部署未启用独立数据库自助配置")
		return
	}
	view, err := a.db.Status(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "status_failed", "无法读取数据库配置")
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (a *API) handleDBTest(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	if a.db == nil {
		writeError(w, http.StatusNotFound, "not_supported", "本部署未启用独立数据库自助配置")
		return
	}
	cand, ok := decodeDBConfig(w, r)
	if !ok {
		return
	}
	if err := a.db.Test(r.Context(), cand); err != nil {
		writeError(w, http.StatusBadRequest, "db_test_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "message": "连接成功"})
}

func (a *API) handleDBApply(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	if a.db == nil {
		writeError(w, http.StatusNotFound, "not_supported", "本部署未启用独立数据库自助配置")
		return
	}
	cand, ok := decodeDBConfig(w, r)
	if !ok {
		return
	}
	mode := strings.TrimSpace(cand.Migrate)
	if mode == "" {
		mode = "none"
	}
	if err := a.db.Apply(r.Context(), cand, mode, agent.Username); err != nil {
		writeError(w, http.StatusBadRequest, "db_apply_failed", err.Error())
		return
	}
	view, err := a.db.Status(r.Context())
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"status": "applied"})
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (a *API) handleDBClear(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	if a.db == nil {
		writeError(w, http.StatusNotFound, "not_supported", "本部署未启用独立数据库自助配置")
		return
	}
	if err := a.db.Clear(r.Context(), agent.Username); err != nil {
		writeError(w, http.StatusBadRequest, "db_clear_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "cleared"})
}

// decodeDBConfig reads and lightly normalises a candidate connection.
func decodeDBConfig(w http.ResponseWriter, r *http.Request) (DBConfig, bool) {
	var cand DBConfig
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&cand); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return DBConfig{}, false
	}
	cand.Driver = strings.ToLower(strings.TrimSpace(cand.Driver))
	cand.Host = strings.TrimSpace(cand.Host)
	cand.Database = strings.TrimSpace(cand.Database)
	cand.User = strings.TrimSpace(cand.User)
	cand.SSLMode = strings.ToLower(strings.TrimSpace(cand.SSLMode))
	return cand, true
}
