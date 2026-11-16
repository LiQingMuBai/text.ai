// Package routing decides which agent receives a conversation. The default
// strategy is "least load with round-robin tie-break": pick the online agent
// that currently owns the fewest open conversations, and when several agents
// share the same load, rotate evenly between them.
package routing

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/masion/textai/internal/hub"
	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/store"
)

// Router assigns conversations to agents.
type Router struct {
	store *store.Store
	hub   *hub.Hub

	mu      sync.Mutex
	rrIndex int
}

// New builds a router.
func New(s *store.Store, h *hub.Hub) *Router {
	return &Router{store: s, hub: h}
}

// Candidate is an agent that could take the conversation together with its
// current load.
type Candidate struct {
	Agent model.Agent
	Load  int
}

// Available returns every agent able to receive new work, sorted by ascending
// load then by id so the result is stable.
func (r *Router) Available(ctx context.Context) ([]Candidate, error) {
	agents, err := r.store.Agents(ctx)
	if err != nil {
		return nil, err
	}
	loads, err := r.store.OpenLoadPerAgent(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]Candidate, 0, len(agents))
	for _, a := range agents {
		if a.Status != model.StatusOnline {
			continue
		}
		if !r.hub.IsAgentOnline(a.ID) {
			continue
		}
		load := loads[a.ID]
		if a.MaxConcurrent > 0 && load >= a.MaxConcurrent {
			continue
		}
		out = append(out, Candidate{Agent: a, Load: load})
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Load != out[j].Load {
			return out[i].Load < out[j].Load
		}
		return out[i].Agent.ID < out[j].Agent.ID
	})
	return out, nil
}

// Assign binds a conversation to the best available agent. It returns the
// chosen agent, and `false` when nobody is available (the conversation stays
// queued).
func (r *Router) Assign(ctx context.Context, convID string) (model.Agent, bool, error) {
	candidates, err := r.Available(ctx)
	if err != nil {
		return model.Agent{}, false, err
	}
	if len(candidates) == 0 {
		return model.Agent{}, false, nil
	}

	// Every candidate here shares the minimal load because the slice is sorted,
	// so simply rotate over the ones matching the best load.
	best := candidates[0].Load
	pool := candidates
	for i, c := range candidates {
		if c.Load != best {
			pool = candidates[:i]
			break
		}
	}

	r.mu.Lock()
	pick := pool[r.rrIndex%len(pool)]
	r.rrIndex++
	r.mu.Unlock()

	if err := r.store.AssignAgent(ctx, convID, pick.Agent.ID); err != nil {
		return model.Agent{}, false, fmt.Errorf("assign conversation %s: %w", convID, err)
	}
	return pick.Agent, true, nil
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
