// Package routing decides which agent receives a conversation. New
// conversations are spread randomly across the available sub-accounts (agents
// with role "agent"). The administrator account is never auto-assigned: admins
// supervise the desk and may still view, claim or reply to every conversation.
package routing

import (
	"context"
	"fmt"
	"math/rand/v2"

	"github.com/masion/textai/internal/hub"
	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/store"
)

// Router assigns conversations to agents.
type Router struct {
	store *store.Store
	hub   *hub.Hub
}

// New builds a router.
func New(s *store.Store, h *hub.Hub) *Router {
	return &Router{store: s, hub: h}
}

// available returns every sub-account able to receive new work. The
// administrator role is skipped on purpose so visitors are only ever routed to
// sub-accounts; admins keep full access to the conversations they claim.
func (r *Router) available(ctx context.Context) ([]model.Agent, error) {
	agents, err := r.store.Agents(ctx)
	if err != nil {
		return nil, err
	}
	loads, err := r.store.OpenLoadPerAgent(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]model.Agent, 0, len(agents))
	for _, a := range agents {
		if a.Role != "agent" {
			continue
		}
		if a.Status != model.StatusOnline {
			continue
		}
		if !r.hub.IsAgentOnline(a.ID) {
			continue
		}
		if a.MaxConcurrent > 0 && loads[a.ID] >= a.MaxConcurrent {
			continue
		}
		out = append(out, a)
	}
	return out, nil
}

// Assign binds a conversation to a randomly chosen available sub-account. It
// returns the chosen agent, and `false` when nobody is available (the
// conversation stays queued).
func (r *Router) Assign(ctx context.Context, convID string) (model.Agent, bool, error) {
	candidates, err := r.available(ctx)
	if err != nil {
		return model.Agent{}, false, err
	}
	if len(candidates) == 0 {
		return model.Agent{}, false, nil
	}

	pick := candidates[rand.IntN(len(candidates))]
	if err := r.store.AssignAgent(ctx, convID, pick.ID); err != nil {
		return model.Agent{}, false, fmt.Errorf("assign conversation %s: %w", convID, err)
	}
	return pick, true, nil
}

// ValidateTransferTarget makes sure a manual transfer points at an agent that
// exists, is online and still has capacity.
func (r *Router) ValidateTransferTarget(ctx context.Context, agentID string) (model.Agent, error) {
	agent, err := r.store.Agent(ctx, agentID)
	if err != nil {
		return agent, err
	}
	if agent.Status != model.StatusOnline {
		return agent, fmt.Errorf("agent %s is %s", agent.DisplayName, agent.Status)
	}
	if !r.hub.IsAgentOnline(agent.ID) {
		return agent, fmt.Errorf("agent %s has no active session", agent.DisplayName)
	}
	loads, err := r.store.OpenLoadPerAgent(ctx)
	if err != nil {
		return agent, err
	}
	if agent.MaxConcurrent > 0 && loads[agent.ID] >= agent.MaxConcurrent {
		return agent, fmt.Errorf("agent %s reached its %d conversation limit", agent.DisplayName, agent.MaxConcurrent)
	}
	return agent, nil
}

// QueuePosition returns the 1-based position of a conversation inside the
// waiting queue, or 0 when it is not queued.
func (r *Router) QueuePosition(ctx context.Context, convID string) (position, ahead int, err error) {
	queue, err := r.store.Queue(ctx)
	if err != nil {
		return 0, 0, err
	}
	for i, c := range queue {
		if c.ID == convID {
			return i + 1, i, nil
		}
	}
	return 0, 0, nil
}

// DrainQueue walks the waiting queue and assigns as many conversations as the
// available agents can absorb. It returns the conversations that found an owner.
func (r *Router) DrainQueue(ctx context.Context) ([]model.Conversation, error) {
	queue, err := r.store.Queue(ctx)
	if err != nil {
		return nil, err
	}

	var assigned []model.Conversation
	for _, conv := range queue {
		agent, ok, err := r.Assign(ctx, conv.ID)
		if err != nil {
			return assigned, err
		}
		if !ok {
			break // no capacity left, the rest stays queued
		}
		conv.AgentID = agent.ID
		conv.AgentName = agent.DisplayName
		conv.Status = model.ConvOpen
		assigned = append(assigned, conv)
	}
	return assigned, nil
}
