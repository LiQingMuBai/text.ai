package service

import (
	"testing"

	"github.com/masion/textai/internal/model"
)

// TestScoreLead exercises the rule engine: each operator, an unknown field, and
// the grade bands derived from the score.
func TestScoreLead(t *testing.T) {
	cfg := model.LeadConfig{
		Rules: []model.LeadRule{
			{ID: "email", Field: "email", Operator: model.LeadOpNotEmpty, Points: 20},
			{ID: "phone", Field: "phone", Operator: model.LeadOpNotEmpty, Points: 20},
			{ID: "company", Field: "company", Operator: model.LeadOpNotEmpty, Points: 20},
			{ID: "intent", Field: "message", Operator: model.LeadOpContains, Value: "报价", Points: 30},
			{ID: "channel", Field: "channel", Operator: model.LeadOpEquals, Value: "web", Points: 10},
			{ID: "custom", Field: "budget", Operator: model.LeadOpNotEmpty, Points: 5},
			{ID: "ghost", Field: "missing", Operator: model.LeadOpNotEmpty, Points: 100},
		},
		ThresholdA: 60,
		ThresholdB: 40,
		ThresholdC: 20,
	}

	cases := []struct {
		name      string
		lead      model.Lead
		wantScore int
		wantGrade string
	}{
		{
			name:      "empty lead is D",
			lead:      model.Lead{},
			wantScore: 0,
			wantGrade: model.LeadGradeD,
		},
		{
			name:      "contact only is C",
			lead:      model.Lead{Email: "a@b.com", Channel: "web"},
			wantScore: 30,
			wantGrade: model.LeadGradeC,
		},
		{
			name:      "email phone channel is B",
			lead:      model.Lead{Email: "a@b.com", Phone: "123", Channel: "web"},
			wantScore: 50,
			wantGrade: model.LeadGradeB,
		},
		{
			name:      "full house plus intent and custom is A",
			lead:      model.Lead{Email: "a@b.com", Phone: "123", Company: "ACME", Message: "想要报价", Channel: "web", Fields: map[string]string{"budget": "10w"}},
			wantScore: 105,
			wantGrade: model.LeadGradeA,
		},
		{
			name:      "case-insensitive contains matches",
			lead:      model.Lead{Message: "please send a 报价 sheet"},
			wantScore: 30,
			wantGrade: model.LeadGradeC,
		},
		{
			name:      "unknown field never matches its rule",
			lead:      model.Lead{Fields: map[string]string{"other": "x"}},
			wantScore: 0,
			wantGrade: model.LeadGradeD,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			score, grade := scoreLead(cfg, tc.lead)
			if score != tc.wantScore || grade != tc.wantGrade {
				t.Fatalf("scoreLead = (%d, %s), want (%d, %s)", score, grade, tc.wantScore, tc.wantGrade)
			}
		})
	}
}

// TestGradeForScore pins the threshold boundaries: A includes its threshold, B
// and C include theirs, and one below C is D.
func TestGradeForScore(t *testing.T) {
	cfg := model.LeadConfig{ThresholdA: 60, ThresholdB: 40, ThresholdC: 20}
	cases := []struct {
		score int
		want  string
	}{
		{0, model.LeadGradeD}, {19, model.LeadGradeD},
		{20, model.LeadGradeC}, {39, model.LeadGradeC},
		{40, model.LeadGradeB}, {59, model.LeadGradeB},
		{60, model.LeadGradeA}, {200, model.LeadGradeA},
	}
	for _, tc := range cases {
		if got := gradeForScore(cfg, tc.score); got != tc.want {
			t.Fatalf("gradeForScore(%d) = %s, want %s", tc.score, got, tc.want)
		}
	}
}

// TestNormalizeLeadConfig checks the invariants the scoring engine relies on:
// well-formed fields and rules, a descending threshold order and a valid
// auto-ticket grade.
func TestNormalizeLeadConfig(t *testing.T) {
	cfg := normalizeLeadConfig(model.LeadConfig{
		Fields: []model.LeadField{
			{Key: "email", Type: model.LeadFieldEmail},
			{Key: "email", Type: model.LeadFieldText},   // duplicate key dropped
			{Key: "weird", Type: "not-a-type"},          // unknown type coerced to text
			{Key: "", Type: model.LeadFieldText},        // empty key dropped
		},
		Rules: []model.LeadRule{
			{Field: "email", Operator: model.LeadOpNotEmpty, Points: 10},
			{Field: "email", Operator: "bogus", Points: 10}, // unknown operator dropped
			{Field: "", Operator: model.LeadOpEquals},       // empty field dropped
		},
		ThresholdA:      10,
		ThresholdB:      50,
		ThresholdC:      40,
		AutoTicketGrade: "Z",
	})

	if len(cfg.Fields) != 2 {
		t.Fatalf("fields = %d, want 2", len(cfg.Fields))
	}
	if cfg.Fields[1].Type != model.LeadFieldText {
		t.Fatalf("unknown type was not coerced: %q", cfg.Fields[1].Type)
	}
	if len(cfg.Rules) != 1 {
		t.Fatalf("rules = %d, want 1", len(cfg.Rules))
	}
	if cfg.Rules[0].ID == "" {
		t.Fatalf("a rule without an id must be assigned one")
	}
	if cfg.ThresholdA != 50 || cfg.ThresholdB != 50 || cfg.ThresholdC != 40 {
		t.Fatalf("thresholds not ordered: A=%d B=%d C=%d", cfg.ThresholdA, cfg.ThresholdB, cfg.ThresholdC)
	}
	if cfg.AutoTicketGrade != "" {
		t.Fatalf("an invalid auto-ticket grade must be cleared, got %q", cfg.AutoTicketGrade)
	}
}

// TestSanitizeLeadFields proves a crafted submission cannot smuggle keys the
// operator never configured, and that disabled fields are ignored.
func TestSanitizeLeadFields(t *testing.T) {
	cfg := model.LeadConfig{Fields: []model.LeadField{
		{Key: "name", Enabled: true},
		{Key: "secret", Enabled: false},
	}}
	got := sanitizeLeadFields(cfg, map[string]string{"name": "  Ada  ", "secret": "x", "injected": "y"})
	if len(got) != 1 || got["name"] != "Ada" {
		t.Fatalf("sanitizeLeadFields = %+v, want only name=Ada", got)
	}
}
