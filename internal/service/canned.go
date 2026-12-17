package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
)

const (
	maxCannedTitle   = 80
	maxCannedContent = 2000
)

// CreateCannedReply persists a new reusable response template. The title is
// the short label agents pick from; the content is what lands in the composer.
func (s *Service) CreateCannedReply(ctx context.Context, actor model.Agent, title, content string) (model.CannedReply, error) {
	title, content, err := sanitizeCanned(title, content)
	if err != nil {
		return model.CannedReply{}, err
	}
	now := time.Now().UTC()
	r := model.CannedReply{
		ID:        id.New("cr"),
		Title:     title,
		Content:   content,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.CreateCannedReply(ctx, r); err != nil {
		return model.CannedReply{}, err
	}
	s.Audit(ctx, actor, "canned.create", r.ID, title)
	return r, nil
}

// UpdateCannedReply changes the title and/or content of an existing template.
func (s *Service) UpdateCannedReply(ctx context.Context, actor model.Agent, id, title, content string) (model.CannedReply, error) {
	title, content, err := sanitizeCanned(title, content)
	if err != nil {
		return model.CannedReply{}, err
	}
	if err := s.store.UpdateCannedReply(ctx, id, title, content); err != nil {
		return model.CannedReply{}, err
	}
	r, err := s.store.CannedReply(ctx, id)
	if err != nil {
		return model.CannedReply{}, err
	}
	s.Audit(ctx, actor, "canned.update", id, title)
	return r, nil
}

// DeleteCannedReply removes a template. Missing ids surface as ErrNotFound.
func (s *Service) DeleteCannedReply(ctx context.Context, actor model.Agent, id string) error {
	if err := s.store.DeleteCannedReply(ctx, id); err != nil {
		return err
	}
	s.Audit(ctx, actor, "canned.delete", id, "")
	return nil
}

// CannedReplies returns every template for the composer picker and the
// settings table.
func (s *Service) CannedReplies(ctx context.Context) ([]model.CannedReply, error) {
	return s.store.CannedReplies(ctx)
}

func sanitizeCanned(title, content string) (string, string, error) {
	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)
	if title == "" {
		return "", "", errors.New("title is required")
	}
	if content == "" {
		return "", "", errors.New("content is required")
	}
	if len([]rune(title)) > maxCannedTitle {
		return "", "", fmt.Errorf("title exceeds %d characters", maxCannedTitle)
	}
	if len([]rune(content)) > maxCannedContent {
		return "", "", fmt.Errorf("content exceeds %d characters", maxCannedContent)
	}
	return title, content, nil
}
