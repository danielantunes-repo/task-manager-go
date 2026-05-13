package task

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/project"
)

type Service struct {
	repo     Repository
	projects project.Repository
}

func NewService(repo Repository, projects project.Repository) *Service {
	return &Service{repo: repo, projects: projects}
}

func (s *Service) ensureProjectOwnership(ctx context.Context, ownerID, projectID uuid.UUID) error {
	p, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if p.OwnerID != ownerID {
		return fmt.Errorf("%w: not project owner", httpx.ErrForbidden)
	}
	return nil
}

func (s *Service) Create(ctx context.Context, ownerID, projectID uuid.UUID, req CreateRequest) (*Response, error) {
	if err := s.ensureProjectOwnership(ctx, ownerID, projectID); err != nil {
		return nil, err
	}
	t := &Task{
		ProjectID:   projectID,
		Title:       req.Title,
		Description: req.Description,
		Status:      defaultIfEmptyStatus(req.Status),
		Priority:    defaultIfEmptyPriority(req.Priority),
		DueDate:     req.DueDate,
		AssignedTo:  req.AssignedTo,
	}
	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}
	r := ToResponse(t)
	return &r, nil
}

func (s *Service) Get(ctx context.Context, ownerID, id uuid.UUID) (*Response, error) {
	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.ensureProjectOwnership(ctx, ownerID, t.ProjectID); err != nil {
		return nil, err
	}
	r := ToResponse(t)
	return &r, nil
}

func (s *Service) List(ctx context.Context, ownerID, projectID uuid.UUID, f Filter, limit, offset int) ([]Response, int64, error) {
	if err := s.ensureProjectOwnership(ctx, ownerID, projectID); err != nil {
		return nil, 0, err
	}
	items, total, err := s.repo.ListByProject(ctx, projectID, f, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	resp := make([]Response, len(items))
	for i := range items {
		resp[i] = ToResponse(&items[i])
	}
	return resp, total, nil
}

func (s *Service) Update(ctx context.Context, ownerID, id uuid.UUID, req UpdateRequest) (*Response, error) {
	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.ensureProjectOwnership(ctx, ownerID, t.ProjectID); err != nil {
		return nil, err
	}
	if req.Title != nil {
		t.Title = *req.Title
	}
	if req.Description != nil {
		t.Description = *req.Description
	}
	if req.Status != nil {
		t.Status = *req.Status
	}
	if req.Priority != nil {
		t.Priority = *req.Priority
	}
	if req.DueDate != nil {
		t.DueDate = req.DueDate
	}
	if req.AssignedTo != nil {
		t.AssignedTo = req.AssignedTo
	}
	if err := s.repo.Update(ctx, t); err != nil {
		return nil, err
	}
	r := ToResponse(t)
	return &r, nil
}

func (s *Service) Delete(ctx context.Context, ownerID, id uuid.UUID) error {
	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.ensureProjectOwnership(ctx, ownerID, t.ProjectID); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func defaultIfEmptyStatus(s Status) Status {
	if s == "" {
		return StatusTodo
	}
	return s
}

func defaultIfEmptyPriority(p Priority) Priority {
	if p == "" {
		return PriorityMedium
	}
	return p
}
