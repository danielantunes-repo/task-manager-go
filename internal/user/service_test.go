package user

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/auth"
	"github.com/dapjw/taskmanager/internal/httpx"
)

type fakeRepo struct {
	users   map[uuid.UUID]*User
	byEmail map[string]*User
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{users: map[uuid.UUID]*User{}, byEmail: map[string]*User{}}
}

func (f *fakeRepo) Create(_ context.Context, u *User) error {
	if _, ok := f.byEmail[u.Email]; ok {
		return errors.New("duplicate")
	}
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	f.users[u.ID] = u
	f.byEmail[u.Email] = u
	return nil
}
func (f *fakeRepo) GetByID(_ context.Context, id uuid.UUID) (*User, error) {
	if u, ok := f.users[id]; ok {
		return u, nil
	}
	return nil, httpx.ErrNotFound
}
func (f *fakeRepo) GetByEmail(_ context.Context, email string) (*User, error) {
	if u, ok := f.byEmail[email]; ok {
		return u, nil
	}
	return nil, httpx.ErrNotFound
}
func (f *fakeRepo) Update(_ context.Context, u *User) error {
	f.users[u.ID] = u
	f.byEmail[u.Email] = u
	return nil
}

func newService() *Service {
	return NewService(newFakeRepo(), auth.NewJWTManager("this-is-a-32-byte-secret-key-1234", time.Hour))
}

func TestRegister_ReturnsTokenAndUser(t *testing.T) {
	s := newService()
	resp, err := s.Register(context.Background(), RegisterRequest{
		Email: "a@b.com", Password: "password1", Name: "Alice",
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if resp.Token == "" || resp.User.Email != "a@b.com" {
		t.Errorf("bad response: %+v", resp)
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	s := newService()
	_, _ = s.Register(context.Background(), RegisterRequest{Email: "a@b.com", Password: "password1", Name: "A"})
	_, err := s.Register(context.Background(), RegisterRequest{Email: "a@b.com", Password: "password1", Name: "A"})
	if !errors.Is(err, httpx.ErrConflict) {
		t.Errorf("err = %v, want ErrConflict", err)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	s := newService()
	_, _ = s.Register(context.Background(), RegisterRequest{Email: "a@b.com", Password: "password1", Name: "A"})
	_, err := s.Login(context.Background(), LoginRequest{Email: "a@b.com", Password: "wrong"})
	if !errors.Is(err, httpx.ErrUnauthorized) {
		t.Errorf("err = %v, want ErrUnauthorized", err)
	}
}

func TestLogin_Success(t *testing.T) {
	s := newService()
	_, _ = s.Register(context.Background(), RegisterRequest{Email: "a@b.com", Password: "password1", Name: "A"})
	resp, err := s.Login(context.Background(), LoginRequest{Email: "a@b.com", Password: "password1"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if resp.Token == "" {
		t.Error("empty token")
	}
}

func TestUpdateMe(t *testing.T) {
	s := newService()
	r, _ := s.Register(context.Background(), RegisterRequest{Email: "a@b.com", Password: "password1", Name: "A"})
	newName := "Alice 2"
	updated, err := s.UpdateMe(context.Background(), r.User.ID, UpdateMeRequest{Name: &newName})
	if err != nil {
		t.Fatalf("UpdateMe: %v", err)
	}
	if updated.Name != "Alice 2" {
		t.Errorf("Name = %q", updated.Name)
	}
}
