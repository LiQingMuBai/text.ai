package api

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"time"

	"github.com/masion/textai/internal/model"
)

// parseWindow reads the from/to query parameters shared by the report and
// export endpoints. Both accept either a date (2006-01-02) or a full RFC3339
// timestamp. Defaults to the last 30 days.
func parseWindow(r *http.Request) (time.Time, time.Time, error) {
	parse := func(raw string, fallback time.Time) (time.Time, error) {
		if raw == "" {
			return fallback, nil
		}
		if t, err := time.Parse(time.RFC3339, raw); err == nil {
			return t.UTC(), nil
		}
		t, err := time.Parse("2006-01-02", raw)
		if err != nil {
			return time.Time{}, err
		}
		return t.UTC(), nil
	}

	now := time.Now().UTC()
	to, err := parse(r.URL.Query().Get("to"), now)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	from, err := parse(r.URL.Query().Get("from"), to.AddDate(0, 0, -29))
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	// A bare "to" date means "through the end of that day".
	if raw := r.URL.Query().Get("to"); len(raw) == len("2006-01-02") {
		to = to.AddDate(0, 0, 1)
	}
	return from, to, nil
}

func (a *API) handleReports(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	from, to, err := parseWindow(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_range", "invalid from/to range")
		return
	}
	report, err := a.svc.Report(r.Context(), from, to)
	if err != nil {
		writeError(w, http.StatusBadRequest, "report_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (a *API) handleReportsCSV(w http.ResponseWriter, r *http.Request, actor model.Agent) {
	from, to, err := parseWindow(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_range", "invalid from/to range")
		return
	}
	convs, err := a.svc.Store().ConversationsBetween(r.Context(), from, to)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "export_failed", err.Error())
		return
	}

	// An agent may only export what they can see: admins get everything, an
	// ordinary agent only their own conversations.
	var rows [][]string
	rows = append(rows, []string{"conversation_id", "site", "channel", "visitor_id", "visitor_name", "agent_name", "status", "created_at", "updated_at", "last_message", "unread_agent"})
	for _, c := range convs {
		if actor.Role != "admin" && c.AgentID != actor.ID {
			continue
		}
		row := []string{
			c.ID, c.SiteKey, c.Channel, c.VisitorID, c.VisitorName, c.AgentName,
			c.Status, c.CreatedAt.Format(time.RFC3339), c.UpdatedAt.Format(time.RFC3339),
			c.LastMessage, strconv.Itoa(c.UnreadAgent),
		}
		for i := range row {
			row[i] = csvSafe(row[i])
		}
		rows = append(rows, row)
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="conversations.csv"`)
	cw := csv.NewWriter(w)
	_ = cw.WriteAll(rows)
}

// csvSafe neutralises spreadsheet formula injection. Spreadsheets treat a cell
// whose first character is =, +, -, @, tab or carriage return as a formula, so
// attacker-controlled text (a visitor name, a message body) could otherwise run
// commands when the export is opened. Prefixing such a cell with a single quote
// forces the value to be read as literal text.
func csvSafe(v string) string {
	if v == "" {
		return v
	}
	switch v[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + v
	default:
		return v
	}
}
