package project

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
)

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(ctx context.Context, ownerID uuid.UUID, req CreateRequest) (*Response, error) {
	p := &Project{OwnerID: ownerID, Name: req.Name, Description: req.Description}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	r := ToResponse(p)
	return &r, nil
}

func (s *Service) Get(ctx context.Context, ownerID, id uuid.UUID) (*Response, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.OwnerID != ownerID {
		return nil, fmt.Errorf("%w: not the owner", httpx.ErrForbidden)
	}
	r := ToResponse(p)
	return &r, nil
}

func (s *Service) List(ctx context.Context, ownerID uuid.UUID, limit, offset int) ([]Response, int64, error) {
	items, total, err := s.repo.ListByOwner(ctx, ownerID, limit, offset)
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
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.OwnerID != ownerID {
		return nil, fmt.Errorf("%w: not the owner", httpx.ErrForbidden)
	}
	if req.Name != nil {
		p.Name = *req.Name
	}
	if req.Description != nil {
		p.Description = *req.Description
	}
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}
	r := ToResponse(p)
	return &r, nil
}

func (s *Service) Delete(ctx context.Context, ownerID, id uuid.UUID) error {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if p.OwnerID != ownerID {
		return fmt.Errorf("%w: not the owner", httpx.ErrForbidden)
	}
	return s.repo.Delete(ctx, id)
}
