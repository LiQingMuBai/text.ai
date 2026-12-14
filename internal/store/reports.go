package store

import (
	"context"
	"fmt"
	"time"

	"github.com/masion/textai/internal/model"
)

// reportRow is one conversation considered by a report, with the timestamps
// needed to derive response and resolution times.
type reportRow struct {
	id           string
	agentID      string
	status       string
	created      time.Time
	updated      time.Time
	firstVisitor time.Time
	firstAgent   time.Time
}

// Report aggregates the back-office analytics over [from, to). Aggregation is
// done in Go rather than SQL so the stored RFC3339 timestamps never have to be
// re-parsed by SQLite's date functions.
func (s *Store) Report(ctx context.Context, from, to time.Time) (model.Report, error) {
	rep := model.Report{
		From:     from,
		To:       to,
		PerAgent: []model.AgentReport{},
		Daily:    []model.DailyPoint{},
	}

	convRows, err := s.reportConversations(ctx, from, to)
	if err != nil {
		return rep, err
	}

	perAgent := map[string]*model.AgentReport{}
	dailyConv := map[string]int{}
	agentRespSum := map[string]float64{}
	agentRespCount := map[string]int{}
	var responseSum, resolutionSum float64
	var responseCount, resolutionCount int

	for _, r := range convRows {
		dailyConv[r.created.UTC().Format("2006-01-02")]++
		if r.status == model.ConvClosed {
			rep.Closed++
			if r.updated.After(r.created) {
				resolutionSum += r.updated.Sub(r.created).Seconds()
				resolutionCount++
			}
		}
		if r.agentID == "" {
			continue
		}
		agentReport(perAgent, r.agentID).Conversations++
		if r.firstAgent.After(r.firstVisitor) && !r.firstVisitor.IsZero() {
			delta := r.firstAgent.Sub(r.firstVisitor).Seconds()
			responseSum += delta
			responseCount++
			agentRespSum[r.agentID] += delta
			agentRespCount[r.agentID]++
		}
	}
	rep.Conversations = len(convRows)

	// Messages in the window: total, per-day, and per-agent. The message rows
	// come from the backend and the owning agent from this database, because a
	// company may keep its transcripts in a server this one cannot join to.
	dailyMsg := map[string]int{}
	msgWindow, err := s.messageBackend().messagesInWindow(ctx, from, to)
	if err != nil {
		return rep, err
	}
	convIDs := make([]string, 0, len(msgWindow))
	seen := map[string]bool{}
	for _, m := range msgWindow {
		if !seen[m.conversationID] {
			seen[m.conversationID] = true
			convIDs = append(convIDs, m.conversationID)
		}
	}
	convAgents, err := s.conversationAgentIDs(ctx, convIDs)
	if err != nil {
		return rep, err
	}
	for _, m := range msgWindow {
		rep.Messages++
		dailyMsg[m.createdAt.UTC().Format("2006-01-02")]++
		if agentID := convAgents[m.conversationID]; agentID != "" {
			agentReport(perAgent, agentID).Messages++
		}
	}

	// Ratings in the window: overall and per-agent.
	agentRatingSum := map[string]float64{}
	agentRatingCount := map[string]int{}
	var ratingSum float64
	ratingRows, err := s.db.QueryContext(ctx, `
        SELECT r.score, c.agent_id FROM ratings r
        JOIN conversations c ON c.id = r.conversation_id
        WHERE r.created_at >= ? AND r.created_at < ?`, fmtTime(from), fmtTime(to))
	if err != nil {
		return rep, fmt.Errorf("report ratings: %w", err)
	}
	defer ratingRows.Close()
	for ratingRows.Next() {
		var score int
		var agentID string
		if err := ratingRows.Scan(&score, &agentID); err != nil {
			return rep, fmt.Errorf("scan report rating: %w", err)
		}
		rep.Ratings++
		ratingSum += float64(score)
		if agentID != "" {
			agentRatingSum[agentID] += float64(score)
			agentRatingCount[agentID]++
		}
	}
	if err := ratingRows.Err(); err != nil {
		return rep, err
	}

	if responseCount > 0 {
		rep.AvgFirstResponse = responseSum / float64(responseCount)
	}
	if resolutionCount > 0 {
		rep.AvgResolution = resolutionSum / float64(resolutionCount)
	}
	if rep.Ratings > 0 {
		rep.AvgRating = ratingSum / float64(rep.Ratings)
	}

	names, err := s.agentNames(ctx)
	if err != nil {
		return rep, err
	}
	for id, ar := range perAgent {
		ar.AgentName = names[id]
		if agentRespCount[id] > 0 {
			ar.AvgResponseSec = agentRespSum[id] / float64(agentRespCount[id])
		}
		if agentRatingCount[id] > 0 {
			ar.AvgRating = agentRatingSum[id] / float64(agentRatingCount[id])
		}
		rep.PerAgent = append(rep.PerAgent, *ar)
	}
	sortAgentReports(rep.PerAgent)
	rep.Daily = buildDaily(from, to, dailyConv, dailyMsg)
	return rep, nil
}

func (s *Store) reportConversations(ctx context.Context, from, to time.Time) ([]reportRow, error) {
	rows, err := s.db.QueryContext(ctx, `
        SELECT c.id, c.agent_id, c.status, c.created_at, c.updated_at
        FROM conversations c
        WHERE c.created_at >= ? AND c.created_at < ?`, fmtTime(from), fmtTime(to))
	if err != nil {
		return nil, fmt.Errorf("report conversations: %w", err)
	}
	defer rows.Close()

	var out []reportRow
	for rows.Next() {
		var (
			r       reportRow
			created string
			updated string
		)
		if err := rows.Scan(&r.id, &r.agentID, &r.status, &created, &updated); err != nil {
			return nil, fmt.Errorf("scan report conversation: %w", err)
		}
		r.created = parseTime(created)
		r.updated = parseTime(updated)
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// The first message each side sent is read from the message backend, which
	// may be the customer's own database and so cannot be a sub-query here. A
	// conversation with no such message keeps a zero time, exactly as it did
	// when the times came from an SQL sub-query that returned NULL.
	backend := s.messageBackend()
	ids := make([]string, 0, len(out))
	for _, r := range out {
		ids = append(ids, r.id)
	}
	firstVisitor, err := backend.firstBySender(ctx, ids, model.SenderVisitor)
	if err != nil {
		return nil, err
	}
	firstAgent, err := backend.firstBySender(ctx, ids, model.SenderAgent)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].firstVisitor = firstVisitor[out[i].id]
		out[i].firstAgent = firstAgent[out[i].id]
	}
	return out, nil
}

// storedMessageTime is one message reduced to what a report needs: when it was
// sent, and which conversation it belongs to. The owning agent is looked up
// separately, because messages may live in another database.
type storedMessageTime struct {
	conversationID string
	createdAt      time.Time
}

// messagesInWindow lists the messages created in [from, to). It reads nothing
// but the messages table, so it runs against a customer's own database.
func (s *Store) messagesInWindow(ctx context.Context, from, to time.Time) ([]storedMessageTime, error) {
	rows, err := s.db.QueryContext(ctx, `
        SELECT conversation_id, created_at FROM messages
        WHERE created_at >= ? AND created_at < ?`, fmtTime(from), fmtTime(to))
	if err != nil {
		return nil, fmt.Errorf("report messages: %w", err)
	}
	defer rows.Close()

	var out []storedMessageTime
	for rows.Next() {
		var convID, created string
		if err := rows.Scan(&convID, &created); err != nil {
			return nil, fmt.Errorf("scan report message: %w", err)
		}
		out = append(out, storedMessageTime{conversationID: convID, createdAt: parseTime(created)})
	}
	return out, rows.Err()
}

// firstBySender maps each conversation to the time of its first message from the
// given sender. The ids are batched because a report over a busy window can
// name more conversations than a backend allows placeholders in one statement.
func (s *Store) firstBySender(ctx context.Context, convIDs []string, senderType string) (map[string]time.Time, error) {
	out := map[string]time.Time{}
	if len(convIDs) == 0 {
		return out, nil
	}
	err := forEachChunk(convIDs, func(batch []string) error {
		args := make([]any, 0, len(batch)+1)
		args = append(args, senderType)
		for _, id := range batch {
			args = append(args, id)
		}
		rows, err := s.db.QueryContext(ctx, `
            SELECT conversation_id, MIN(created_at) FROM messages
            WHERE sender_type = ? AND conversation_id IN (`+placeholders(len(batch))+`)
            GROUP BY conversation_id`, args...)
		if err != nil {
			return fmt.Errorf("report first message: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var convID, created string
			if err := rows.Scan(&convID, &created); err != nil {
				return fmt.Errorf("scan first message: %w", err)
			}
			out[convID] = parseTime(created)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// conversationAgentIDs resolves the agent owning each of the given
// conversations, so messages can be attributed without a join across
// databases.
func (s *Store) conversationAgentIDs(ctx context.Context, convIDs []string) (map[string]string, error) {
	out := map[string]string{}
	if len(convIDs) == 0 {
		return out, nil
	}
	err := forEachChunk(convIDs, func(batch []string) error {
		args := make([]any, 0, len(batch))
		for _, id := range batch {
			args = append(args, id)
		}
		rows, err := s.db.QueryContext(ctx,
			`SELECT id, agent_id FROM conversations WHERE id IN (`+placeholders(len(batch))+`)`, args...)
		if err != nil {
			return fmt.Errorf("resolve conversation agents: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var id, agentID string
			if err := rows.Scan(&id, &agentID); err != nil {
				return fmt.Errorf("scan conversation agent: %w", err)
			}
			out[id] = agentID
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) agentNames(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, display_name FROM agents`)
	if err != nil {
		return nil, fmt.Errorf("agent names: %w", err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, fmt.Errorf("scan agent name: %w", err)
		}
		out[id] = name
	}
	return out, rows.Err()
}

func agentReport(m map[string]*model.AgentReport, id string) *model.AgentReport {
	if m[id] == nil {
		m[id] = &model.AgentReport{AgentID: id}
	}
	return m[id]
}

// sortAgentReports orders the per-agent list by conversation count, highest
// first, with insertion sort (the list is small).
func sortAgentReports(list []model.AgentReport) {
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && list[j].Conversations > list[j-1].Conversations; j-- {
			list[j], list[j-1] = list[j-1], list[j]
		}
	}
}

func buildDaily(from, to time.Time, conv, msg map[string]int) []model.DailyPoint {
	var out []model.DailyPoint
	start := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	end := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, time.UTC)
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		out = append(out, model.DailyPoint{Date: key, Conversations: conv[key], Messages: msg[key]})
	}
	return out
}

// ConversationsBetween returns the conversations opened in [from, to), newest
// first, for the CSV export.
func (s *Store) ConversationsBetween(ctx context.Context, from, to time.Time) ([]model.Conversation, error) {
	rows, err := s.db.QueryContext(ctx,
		conversationSelect+` WHERE c.created_at >= ? AND c.created_at < ? ORDER BY c.created_at DESC LIMIT 5000`,
		fmtTime(from), fmtTime(to))
	if err != nil {
		return nil, fmt.Errorf("export conversations: %w", err)
	}
	defer rows.Close()

	var out []model.Conversation
	for rows.Next() {
		c, err := s.scanConversation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
