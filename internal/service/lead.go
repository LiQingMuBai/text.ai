package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/store"
)

const (
	maxLeadName     = 120
	maxLeadEmail    = 191
	maxLeadPhone    = 64
	maxLeadCompany  = 191
	maxLeadMessage  = 2000
	maxLeadFieldVal = 500
	maxLeadFields   = 20
	maxLeadRules    = 50
)

// leadStatuses and leadGrades are the values the console may send. Anything
// else is rejected at the service boundary so the database never holds a value
// the UI cannot render.
var (
	leadStatuses = map[string]bool{
		model.LeadNew: true, model.LeadContacted: true, model.LeadQualified: true,
		model.LeadWon: true, model.LeadLost: true,
	}
	leadGrades = map[string]bool{
		model.LeadGradeA: true, model.LeadGradeB: true, model.LeadGradeC: true, model.LeadGradeD: true,
	}
	leadFieldTypes = map[string]bool{
		model.LeadFieldText: true, model.LeadFieldEmail: true, model.LeadFieldPhone: true,
		model.LeadFieldCompany: true, model.LeadFieldTextarea: true, model.LeadFieldSelect: true,
	}
	leadOperators = map[string]bool{
		model.LeadOpContains: true, model.LeadOpEquals: true, model.LeadOpNotEmpty: true,
	}
	// leadGradeRank orders grades from hottest (A) to coldest (D), so a numeric
	// comparison decides whether a lead is at least as hot as a threshold.
	leadGradeRank = map[string]int{
		model.LeadGradeA: 0, model.LeadGradeB: 1, model.LeadGradeC: 2, model.LeadGradeD: 3,
	}
)

// LeadDetail is a lead together with its event timeline.
type LeadDetail struct {
	Lead   model.Lead        `json:"lead"`
	Events []model.LeadEvent `json:"events"`
}

// LeadPatch describes the fields of a lead an update may change. A nil pointer
// means "leave as is", so an empty string can be cleared deliberately.
type LeadPatch struct {
	Status  *string
	Grade   *string
	OwnerID *string
}

// CaptureLeadInput is the payload of a capture submission from the widget or an
// inbound channel. Contact details (email or phone) are required: a record
// without any way to follow up is not a lead.
type CaptureLeadInput struct {
	SiteKey        string
	VisitorID      string
	ConversationID string
	Channel        string
	Name           string
	Email          string
	Phone          string
	Company        string
	Message        string
	Fields         map[string]string
	Source         map[string]string
}

// leadConfigKey namespaces a site's lead configuration inside the settings
// table, keeping it apart from the widget config so neither can corrupt the
// other.
func leadConfigKey(siteKey string) string { return "lead_config:" + siteKey }

// DefaultLeadConfig is the capture and qualification configuration a site
// starts with: a short pre-chat form and a handful of positive signals tuned so
// that filling everything in yields grade A. Capture ships off so a fresh site
// collects nothing until an operator turns it on.
func DefaultLeadConfig() model.LeadConfig {
	return model.LeadConfig{
		Enabled: false,
		Title:   "请留下联系方式",
		Intro:   "方便我们更快为您安排专属顾问，请留下联系方式。",
		Fields: []model.LeadField{
			{Key: "name", Label: "您的称呼", Type: model.LeadFieldText, Required: true, Enabled: true},
			{Key: "email", Label: "邮箱", Type: model.LeadFieldEmail, Enabled: true},
			{Key: "phone", Label: "手机号", Type: model.LeadFieldPhone, Enabled: true},
			{Key: "company", Label: "公司名称", Type: model.LeadFieldCompany, Enabled: true},
			{Key: "message", Label: "需求描述", Type: model.LeadFieldTextarea, Enabled: true},
		},
		Rules: []model.LeadRule{
			{ID: "email", Label: "留下邮箱", Field: "email", Operator: model.LeadOpNotEmpty, Points: 20},
			{ID: "phone", Label: "留下电话", Field: "phone", Operator: model.LeadOpNotEmpty, Points: 20},
			{ID: "company", Label: "填写公司", Field: "company", Operator: model.LeadOpNotEmpty, Points: 20},
			{ID: "message", Label: "描述需求", Field: "message", Operator: model.LeadOpNotEmpty, Points: 10},
		},
		ThresholdA: 60,
		ThresholdB: 40,
		ThresholdC: 20,
	}
}

// LeadConfig returns the stored configuration for a site, falling back to the
// defaults when the site has never been configured or the stored blob is
// unreadable.
func (s *Service) LeadConfig(ctx context.Context, siteKey string) model.LeadConfig {
	if siteKey == "" {
		siteKey = s.cfg.DefaultSiteKey
	}
	raw, ok, err := s.store.Setting(ctx, leadConfigKey(siteKey))
	if err != nil || !ok || raw == "" {
		return DefaultLeadConfig()
	}
	var cfg model.LeadConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return DefaultLeadConfig()
	}
	return normalizeLeadConfig(cfg)
}

// SaveLeadConfig validates, normalizes and persists a site's lead
// configuration, then returns the stored value.
func (s *Service) SaveLeadConfig(ctx context.Context, actor model.Agent, siteKey string, cfg model.LeadConfig) (model.LeadConfig, error) {
	if siteKey == "" {
		siteKey = s.cfg.DefaultSiteKey
	}
	cfg = normalizeLeadConfig(cfg)
	raw, err := json.Marshal(cfg)
	if err != nil {
		return model.LeadConfig{}, fmt.Errorf("encode lead config: %w", err)
	}
	if err := s.store.SetSetting(ctx, leadConfigKey(siteKey), string(raw)); err != nil {
		return model.LeadConfig{}, err
	}
	s.Audit(ctx, actor, "lead.config", siteKey, "")
	return cfg, nil
}

// normalizeLeadConfig cleans a configuration so the capture form and the
// scoring engine only ever see well-formed input: unknown field types and
// operators are dropped, field keys are de-duplicated, and thresholds are kept
// in a descending order.
func normalizeLeadConfig(cfg model.LeadConfig) model.LeadConfig {
	fields := make([]model.LeadField, 0, len(cfg.Fields))
	seen := make(map[string]bool, len(cfg.Fields))
	for _, f := range cfg.Fields {
		key := strings.TrimSpace(f.Key)
		if key == "" || seen[key] || len(fields) >= maxLeadFields {
			continue
		}
		if !leadFieldTypes[f.Type] {
			f.Type = model.LeadFieldText
		}
		seen[key] = true
		f.Key = key
		f.Label = truncateRunes(strings.TrimSpace(f.Label), 40)
		fields = append(fields, f)
	}
	cfg.Fields = fields

	rules := make([]model.LeadRule, 0, len(cfg.Rules))
	for _, r := range cfg.Rules {
		if len(rules) >= maxLeadRules {
			break
		}
		r.Field = strings.TrimSpace(r.Field)
		r.Label = truncateRunes(strings.TrimSpace(r.Label), 60)
		r.Value = truncateRunes(strings.TrimSpace(r.Value), 120)
		if r.ID == "" {
			r.ID = id.New("rule")
		}
		if r.Field == "" || !leadOperators[r.Operator] {
			continue
		}
		rules = append(rules, r)
	}
	cfg.Rules = rules

	// Thresholds must satisfy A >= B >= C so the grade bands never overlap.
	if cfg.ThresholdA < cfg.ThresholdB {
		cfg.ThresholdA = cfg.ThresholdB
	}
	if cfg.ThresholdB < cfg.ThresholdC {
		cfg.ThresholdB = cfg.ThresholdC
	}
	if cfg.ThresholdC < 0 {
		cfg.ThresholdC = 0
	}
	if cfg.AutoTicketGrade != "" && !leadGrades[cfg.AutoTicketGrade] {
		cfg.AutoTicketGrade = ""
	}
	cfg.Title = truncateRunes(strings.TrimSpace(cfg.Title), 60)
	cfg.Intro = truncateRunes(strings.TrimSpace(cfg.Intro), 200)
	return cfg
}

// CaptureLead records a prospect. It de-duplicates on email/phone within a
// site (merging a repeat submission into the original record), scores and
// grades the lead, appends a timeline event and, when configured, opens a
// follow-up ticket. It is the single entry point used by the public widget
// endpoint and by inbound channels.
func (s *Service) CaptureLead(ctx context.Context, in CaptureLeadInput) (model.Lead, error) {
	if in.SiteKey == "" {
		in.SiteKey = s.cfg.DefaultSiteKey
	}
	email := strings.TrimSpace(in.Email)
	phone := strings.TrimSpace(in.Phone)
	if email == "" && phone == "" {
		return model.Lead{}, errors.New("an email or phone number is required")
	}
	if len([]rune(email)) > maxLeadEmail {
		return model.Lead{}, fmt.Errorf("email exceeds %d characters", maxLeadEmail)
	}
	if len([]rune(phone)) > maxLeadPhone {
		return model.Lead{}, fmt.Errorf("phone exceeds %d characters", maxLeadPhone)
	}
	if len([]rune(in.Message)) > maxLeadMessage {
		return model.Lead{}, fmt.Errorf("message exceeds %d characters", maxLeadMessage)
	}

	cfg := s.LeadConfig(ctx, in.SiteKey)
	now := time.Now().UTC()

	lead := model.Lead{
		SiteKey:        in.SiteKey,
		VisitorID:      strings.TrimSpace(in.VisitorID),
		ConversationID: strings.TrimSpace(in.ConversationID),
		Channel:        truncateRunes(strings.TrimSpace(in.Channel), 16),
		Name:           truncateRunes(strings.TrimSpace(in.Name), maxLeadName),
		Email:          email,
		Phone:          phone,
		Company:        truncateRunes(strings.TrimSpace(in.Company), maxLeadCompany),
		Message:        truncateRunes(strings.TrimSpace(in.Message), maxLeadMessage),
		Fields:         sanitizeLeadFields(cfg, in.Fields),
		Status:         model.LeadNew,
		Source:         sanitizeStringMap(in.Source, 20, 200),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	lead.Score, lead.Grade = scoreLead(cfg, lead)

	// Merge into an existing record when the same contact was captured before,
	// so a repeat visitor is enriched rather than duplicated.
	existing, err := s.store.LeadByContact(ctx, in.SiteKey, email, phone)
	switch {
	case err == nil:
		existing.Name = firstNonEmpty(lead.Name, existing.Name)
		existing.Company = firstNonEmpty(lead.Company, existing.Company)
		existing.Phone = firstNonEmpty(lead.Phone, existing.Phone)
		existing.Email = firstNonEmpty(lead.Email, existing.Email)
		existing.Message = lead.Message
		existing.Channel = firstNonEmpty(lead.Channel, existing.Channel)
		existing.VisitorID = firstNonEmpty(lead.VisitorID, existing.VisitorID)
		existing.ConversationID = firstNonEmpty(lead.ConversationID, existing.ConversationID)
		existing.Fields = mergeStringMaps(existing.Fields, lead.Fields)
		existing.Source = mergeStringMaps(existing.Source, lead.Source)
		existing.Score, existing.Grade = scoreLead(cfg, existing)
		existing.UpdatedAt = now
		if err := s.store.UpdateLead(ctx, existing); err != nil {
			return model.Lead{}, err
		}
		s.recordLeadEvent(ctx, existing.ID, "merged", fmt.Sprintf("score=%d grade=%s", existing.Score, existing.Grade), model.Agent{})
		s.maybeAutoTicket(ctx, cfg, existing)
		return s.store.Lead(ctx, existing.ID)
	case errors.Is(err, store.ErrNotFound):
		// fall through to create
	default:
		return model.Lead{}, err
	}

	lead.ID = id.New("lead")
	if err := s.store.CreateLead(ctx, lead); err != nil {
		return model.Lead{}, err
	}
	s.recordLeadEvent(ctx, lead.ID, "captured", fmt.Sprintf("score=%d grade=%s", lead.Score, lead.Grade), model.Agent{})
	s.maybeAutoTicket(ctx, cfg, lead)
	return s.store.Lead(ctx, lead.ID)
}

// scoreLead runs the qualification rules against a lead and returns the total
// score and the resulting grade. It is a pure function so the same rules can be
// replayed when a lead is edited.
func scoreLead(cfg model.LeadConfig, l model.Lead) (int, string) {
	score := 0
	for _, r := range cfg.Rules {
		if leadFieldMatches(r, l) {
			score += r.Points
		}
	}
	return score, gradeForScore(cfg, score)
}

// leadFieldMatches reports whether one rule matches. Field may name a built-in
// column (name/email/phone/company/message/channel) or a custom field key; an
// unknown field never matches.
func leadFieldMatches(r model.LeadRule, l model.Lead) bool {
	var value string
	switch r.Field {
	case "name":
		value = l.Name
	case "email":
		value = l.Email
	case "phone":
		value = l.Phone
	case "company":
		value = l.Company
	case "message":
		value = l.Message
	case "channel":
		value = l.Channel
	default:
		value = l.Fields[r.Field]
	}
	value = strings.TrimSpace(value)
	switch r.Operator {
	case model.LeadOpNotEmpty:
		return value != ""
	case model.LeadOpEquals:
		return r.Value != "" && strings.EqualFold(value, strings.TrimSpace(r.Value))
	case model.LeadOpContains:
		return r.Value != "" && strings.Contains(strings.ToLower(value), strings.ToLower(strings.TrimSpace(r.Value)))
	default:
		return false
	}
}

// gradeForScore maps a score to a grade using the configured thresholds.
func gradeForScore(cfg model.LeadConfig, score int) string {
	switch {
	case score >= cfg.ThresholdA:
		return model.LeadGradeA
	case score >= cfg.ThresholdB:
		return model.LeadGradeB
	case score >= cfg.ThresholdC:
		return model.LeadGradeC
	default:
		return model.LeadGradeD
	}
}

// maybeAutoTicket opens a follow-up ticket when the lead is at least as hot as
// the configured grade. The action is best-effort: a failure is logged by the
// caller path and never fails the capture itself.
func (s *Service) maybeAutoTicket(ctx context.Context, cfg model.LeadConfig, l model.Lead) {
	if !cfg.AutoTicket || cfg.AutoTicketGrade == "" {
		return
	}
	// A site with the ticket module switched off gets no auto-ticket, even
	// when the lead rules ask for one.
	if !s.TicketModuleEnabled(ctx, l.SiteKey) {
		return
	}
	if leadGradeRank[l.Grade] > leadGradeRank[cfg.AutoTicketGrade] {
		return
	}
	name := firstNonEmpty(l.Name, l.Company, l.Email, l.Phone, l.ID)
	subject := fmt.Sprintf("新线索 · %s（%s级）", name, l.Grade)
	description := leadSummary(l)
	ticket, err := s.CreateTicket(ctx, model.Agent{}, subject, description, model.TicketHigh, "lead", l.VisitorID, l.ConversationID)
	if err != nil {
		return
	}
	s.recordLeadEvent(ctx, l.ID, "ticket", ticket.ID, model.Agent{})
}

// leadSummary renders a lead's captured details as a plain-text block for a
// ticket description.
func leadSummary(l model.Lead) string {
	var b strings.Builder
	if l.Name != "" {
		fmt.Fprintf(&b, "姓名：%s\n", l.Name)
	}
	if l.Email != "" {
		fmt.Fprintf(&b, "邮箱：%s\n", l.Email)
	}
	if l.Phone != "" {
		fmt.Fprintf(&b, "电话：%s\n", l.Phone)
	}
	if l.Company != "" {
		fmt.Fprintf(&b, "公司：%s\n", l.Company)
	}
	if l.Message != "" {
		fmt.Fprintf(&b, "需求：%s\n", l.Message)
	}
	fmt.Fprintf(&b, "评分：%d（%s级）\n", l.Score, l.Grade)
	if len(l.Source) > 0 {
		keys := []string{"channel", "referrer", "landingPage", "utmSource", "utmMedium", "utmCampaign"}
		for _, k := range keys {
			if v := l.Source[k]; v != "" {
				fmt.Fprintf(&b, "%s：%s\n", k, v)
			}
		}
	}
	return strings.TrimSpace(b.String())
}

// Leads lists leads for the console.
func (s *Service) Leads(ctx context.Context, f model.LeadFilter) ([]model.Lead, error) {
	return s.store.Leads(ctx, f)
}

// LeadDetail loads one lead and its event timeline.
func (s *Service) LeadDetail(ctx context.Context, leadID string) (LeadDetail, error) {
	l, err := s.store.Lead(ctx, leadID)
	if err != nil {
		return LeadDetail{}, err
	}
	events, err := s.store.LeadEvents(ctx, leadID)
	if err != nil {
		return LeadDetail{}, err
	}
	if events == nil {
		events = []model.LeadEvent{}
	}
	return LeadDetail{Lead: l, Events: events}, nil
}

// LeadStats returns the pipeline counters for the console badges.
func (s *Service) LeadStats(ctx context.Context) (model.LeadStats, error) {
	byGrade, byStatus, total, err := s.store.LeadCounts(ctx)
	if err != nil {
		return model.LeadStats{}, err
	}
	return model.LeadStats{Total: total, ByGrade: byGrade, ByStatus: byStatus}, nil
}

// UpdateLead applies a partial change (status, grade or owner) and records a
// timeline event for each field that actually changed.
func (s *Service) UpdateLead(ctx context.Context, actor model.Agent, leadID string, patch LeadPatch) (model.Lead, error) {
	l, err := s.store.Lead(ctx, leadID)
	if err != nil {
		return model.Lead{}, err
	}
	if patch.Status != nil {
		status := strings.TrimSpace(*patch.Status)
		if !leadStatuses[status] {
			return model.Lead{}, fmt.Errorf("invalid status %q", status)
		}
		if status != l.Status {
			l.Status = status
			s.recordLeadEvent(ctx, l.ID, "status", status, actor)
		}
	}
	if patch.Grade != nil {
		grade := strings.TrimSpace(*patch.Grade)
		if !leadGrades[grade] {
			return model.Lead{}, fmt.Errorf("invalid grade %q", grade)
		}
		if grade != l.Grade {
			l.Grade = grade
			s.recordLeadEvent(ctx, l.ID, "grade", grade, actor)
		}
	}
	if patch.OwnerID != nil {
		owner := strings.TrimSpace(*patch.OwnerID)
		if owner != l.OwnerID {
			l.OwnerID = owner
			s.recordLeadEvent(ctx, l.ID, "owner", owner, actor)
		}
	}
	l.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateLead(ctx, l); err != nil {
		return model.Lead{}, err
	}
	s.Audit(ctx, actor, "lead.update", l.ID, l.Status)
	return s.store.Lead(ctx, l.ID)
}

// DeleteLead removes a lead and its timeline. Missing ids surface as
// ErrNotFound.
func (s *Service) DeleteLead(ctx context.Context, actor model.Agent, leadID string) error {
	if err := s.store.DeleteLead(ctx, leadID); err != nil {
		return err
	}
	s.Audit(ctx, actor, "lead.delete", leadID, "")
	return nil
}

// recordLeadEvent appends one entry to a lead's timeline. Timeline writes are
// best-effort: a failure must never fail the capture or update it accompanies.
func (s *Service) recordLeadEvent(ctx context.Context, leadID, eventType, detail string, actor model.Agent) {
	_ = s.store.CreateLeadEvent(ctx, model.LeadEvent{
		ID:        id.New("lev"),
		LeadID:    leadID,
		Type:      eventType,
		Detail:    detail,
		ActorID:   actor.ID,
		ActorName: actor.DisplayName,
		CreatedAt: time.Now().UTC(),
	})
}

// sanitizeLeadFields keeps only the values of enabled, configured fields, so a
// crafted submission cannot smuggle arbitrary keys into the stored JSON.
func sanitizeLeadFields(cfg model.LeadConfig, in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := map[string]string{}
	for _, f := range cfg.Fields {
		if !f.Enabled {
			continue
		}
		if v, ok := in[f.Key]; ok {
			v = truncateRunes(strings.TrimSpace(v), maxLeadFieldVal)
			if v != "" {
				out[f.Key] = v
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// sanitizeStringMap trims and truncates a map's values, dropping empties and
// capping the number of entries.
func sanitizeStringMap(in map[string]string, maxEntries, maxLen int) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		if len(out) >= maxEntries {
			break
		}
		k = truncateRunes(strings.TrimSpace(k), 40)
		v = truncateRunes(strings.TrimSpace(v), maxLen)
		if k != "" && v != "" {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// mergeStringMaps overlays newer values onto a base map, returning nil when the
// result would be empty.
func mergeStringMaps(base, overlay map[string]string) map[string]string {
	if len(base) == 0 && len(overlay) == 0 {
		return nil
	}
	out := make(map[string]string, len(base)+len(overlay))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overlay {
		out[k] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// truncateRunes caps a string at limit runes, counting characters rather than
// bytes so a multi-byte label is never cut mid-character.
func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}
