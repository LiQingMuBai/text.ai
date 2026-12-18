package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
)

// openLeadStore opens a full SQLite store in a temp file so the leads schema,
// its indexes and the owner join are all exercised.
func openLeadStore(t *testing.T) *Store {
	t.Helper()
	ctx := context.Background()
	dsn := t.TempDir() + "/leads.db"
	st, err := Open(ctx, Options{DSN: dsn})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	// A second open of the same file must be a no-op: the schema and its
	// indexes are idempotent.
	second, err := Open(ctx, Options{DSN: dsn})
	if err != nil {
		t.Fatalf("re-open store: %v", err)
	}
	_ = second.Close()
	return st
}

// TestLeadCRUD covers the capture, read, list, count, timeline and delete
// round-trip, including the JSON columns and the owner-name join.
func TestLeadCRUD(t *testing.T) {
	ctx := context.Background()
	st := openLeadStore(t)
	now := time.Now().UTC()

	agent := model.Agent{
		ID: id.New("agt"), Username: "owner-" + id.New("u"), DisplayName: "Owner",
		Role: model.RoleAgent, Status: model.StatusOffline, MaxConcurrent: 5, CreatedAt: now,
	}
	if err := st.CreateAgent(ctx, agent, "hash"); err != nil {
		t.Fatalf("create agent: %v", err)
	}

	lead := model.Lead{
		ID: id.New("lead"), SiteKey: "demo", Channel: model.ChannelWeb,
		Name: "Ada", Email: "ada@example.com", Phone: "13800000000", Company: "ACME",
		Message: "hello", Fields: map[string]string{"budget": "10w"},
		Score: 70, Grade: model.LeadGradeA, Status: model.LeadNew, OwnerID: agent.ID,
		Source:    map[string]string{"utmSource": "ads"},
		CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateLead(ctx, lead); err != nil {
		t.Fatalf("create lead: %v", err)
	}

	got, err := st.Lead(ctx, lead.ID)
	if err != nil {
		t.Fatalf("load lead: %v", err)
	}
	if got.Fields["budget"] != "10w" || got.Source["utmSource"] != "ads" {
		t.Fatalf("JSON columns did not round-trip: fields=%v source=%v", got.Fields, got.Source)
	}
	if got.OwnerName != "Owner" {
		t.Fatalf("owner name join = %q, want Owner", got.OwnerName)
	}

	// Update writes back every mutable column.
	got.Status = model.LeadQualified
	got.OwnerID = ""
	got.UpdatedAt = now.Add(time.Minute)
	if err := st.UpdateLead(ctx, got); err != nil {
		t.Fatalf("update lead: %v", err)
	}
	reloaded, err := st.Lead(ctx, lead.ID)
	if err != nil {
		t.Fatalf("reload lead: %v", err)
	}
	if reloaded.Status != model.LeadQualified || reloaded.OwnerName != "" {
		t.Fatalf("update did not apply: %+v", reloaded)
	}

	// A missing id surfaces as ErrNotFound.
	if _, err := st.Lead(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing lead error = %v, want ErrNotFound", err)
	}

	// The list filter narrows by grade.
	list, err := st.Leads(ctx, model.LeadFilter{Grade: model.LeadGradeA})
	if err != nil || len(list) != 1 {
		t.Fatalf("list by grade = %d, %v", len(list), err)
	}

	// Counters split by grade and status.
	byGrade, byStatus, total, err := st.LeadCounts(ctx)
	if err != nil || total != 1 {
		t.Fatalf("counts = %d, %v", total, err)
	}
	if byGrade[model.LeadGradeA] != 1 || byStatus[model.LeadQualified] != 1 {
		t.Fatalf("counts by grade/status wrong: %v %v", byGrade, byStatus)
	}

	// The timeline survives and is deleted together with the lead.
	if err := st.CreateLeadEvent(ctx, model.LeadEvent{
		ID: id.New("lev"), LeadID: lead.ID, Type: "captured", CreatedAt: now,
	}); err != nil {
		t.Fatalf("create event: %v", err)
	}
	events, err := st.LeadEvents(ctx, lead.ID)
	if err != nil || len(events) != 1 {
		t.Fatalf("events = %d, %v", len(events), err)
	}

	if err := st.DeleteLead(ctx, lead.ID); err != nil {
		t.Fatalf("delete lead: %v", err)
	}
	if _, err := st.Lead(ctx, lead.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("lead still present after delete: %v", err)
	}
	if events, _ := st.LeadEvents(ctx, lead.ID); len(events) != 0 {
		t.Fatalf("events were not cascaded on delete: %d", len(events))
	}
}

// TestLeadByContact proves de-duplication matches on either contact detail
// within the same site and never crosses sites.
func TestLeadByContact(t *testing.T) {
	ctx := context.Background()
	st := openLeadStore(t)
	now := time.Now().UTC()

	base := model.Lead{
		ID: id.New("lead"), SiteKey: "demo", Email: "same@example.com", Phone: "139",
		Status: model.LeadNew, Grade: model.LeadGradeC, CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateLead(ctx, base); err != nil {
		t.Fatalf("create lead: %v", err)
	}

	byEmail, err := st.LeadByContact(ctx, "demo", "same@example.com", "")
	if err != nil || byEmail.ID != base.ID {
		t.Fatalf("by email = %q, %v", byEmail.ID, err)
	}
	byPhone, err := st.LeadByContact(ctx, "demo", "", "139")
	if err != nil || byPhone.ID != base.ID {
		t.Fatalf("by phone = %q, %v", byPhone.ID, err)
	}

	// No contact details never matches.
	if _, err := st.LeadByContact(ctx, "demo", "", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty contact = %v, want ErrNotFound", err)
	}
	// A different site must not see the lead.
	if _, err := st.LeadByContact(ctx, "other", "same@example.com", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-site match = %v, want ErrNotFound", err)
	}
}
