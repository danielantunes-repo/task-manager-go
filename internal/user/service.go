package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/auth"
	"github.com/dapjw/taskmanager/internal/httpx"
)

type Service struct {
	repo Repository
	jm   *auth.JWTManager
}

func NewService(repo Repository, jm *auth.JWTManager) *Service {
	return &Service{repo: repo, jm: jm}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error) {
	existing, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil && !errors.Is(err, httpx.ErrNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("%w: email already registered", httpx.ErrConflict)
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	u := &User{Email: req.Email, Password: hash, Name: req.Name}
	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}
	tok, err := s.jm.Generate(u.ID, u.Email)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{User: ToResponse(u), Token: tok}, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
	u, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, httpx.ErrNotFound) {
			return nil, fmt.Errorf("%w: invalid credentials", httpx.ErrUnauthorized)
		}
		return nil, err
	}
	if err := auth.ComparePassword(u.Password, req.Password); err != nil {
		return nil, fmt.Errorf("%w: invalid credentials", httpx.ErrUnauthorized)
	}
	tok, err := s.jm.Generate(u.ID, u.Email)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{User: ToResponse(u), Token: tok}, nil
}

func (s *Service) GetMe(ctx context.Context, id uuid.UUID) (*Response, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	r := ToResponse(u)
	return &r, nil
}

func (s *Service) UpdateMe(ctx context.Context, id uuid.UUID, req UpdateMeRequest) (*Response, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Email != nil {
		u.Email = *req.Email
	}
	if req.Name != nil {
		u.Name = *req.Name
	}
	if err := s.repo.Update(ctx, u); err != nil {
		return nil, err
	}
	r := ToResponse(u)
	return &r, nil
}
