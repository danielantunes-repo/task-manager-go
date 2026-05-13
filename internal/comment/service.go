package comment

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/project"
	"github.com/dapjw/taskmanager/internal/task"
)

type Service struct {
	repo     Repository
	tasks    task.Repository
	projects project.Repository
}

func NewService(repo Repository, tasks task.Repository, projects project.Repository) *Service {
	return &Service{repo: repo, tasks: tasks, projects: projects}
}

func (s *Service) ensureTaskAccess(ctx context.Context, userID, taskID uuid.UUID) (*task.Task, error) {
	t, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	p, err := s.projects.GetByID(ctx, t.ProjectID)
	if err != nil {
		return nil, err
	}
	if p.OwnerID != userID {
		return nil, fmt.Errorf("%w: not project owner", httpx.ErrForbidden)
	}
	return t, nil
}

func (s *Service) Create(ctx context.Context, userID, taskID uuid.UUID, req CreateRequest) (*Response, error) {
	if _, err := s.ensureTaskAccess(ctx, userID, taskID); err != nil {
		return nil, err
	}
	c := &Comment{TaskID: taskID, AuthorID: userID, Body: req.Body}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	r := ToResponse(c)
	return &r, nil
}

func (s *Service) List(ctx context.Context, userID, taskID uuid.UUID, limit, offset int) ([]Response, int64, error) {
	if _, err := s.ensureTaskAccess(ctx, userID, taskID); err != nil {
		return nil, 0, err
	}
	items, total, err := s.repo.ListByTask(ctx, taskID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	resp := make([]Response, len(items))
	for i := range items {
		resp[i] = ToResponse(&items[i])
	}
	return resp, total, nil
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if c.AuthorID != userID {
		return fmt.Errorf("%w: only the author can delete", httpx.ErrForbidden)
	}
	return s.repo.Delete(ctx, id)
}
