package project

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
)

type fakeRepo struct {
	items map[uuid.UUID]*Project
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{items: map[uuid.UUID]*Project{}}
}

func (f *fakeRepo) Create(_ context.Context, p *Project) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	f.items[p.ID] = p
	return nil
}
func (f *fakeRepo) GetByID(_ context.Context, id uuid.UUID) (*Project, error) {
	if p, ok := f.items[id]; ok {
		return p, nil
	}
	return nil, httpx.ErrNotFound
}
func (f *fakeRepo) ListByOwner(_ context.Context, owner uuid.UUID, limit, offset int) ([]Project, int64, error) {
	var out []Project
	for _, p := range f.items {
		if p.OwnerID == owner {
			out = append(out, *p)
		}
	}
	return out, int64(len(out)), nil
}
func (f *fakeRepo) Update(_ context.Context, p *Project) error {
	f.items[p.ID] = p
	return nil
}
func (f *fakeRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(f.items, id)
	return nil
}

func TestProjectService_CreateAndGet(t *testing.T) {
	s := NewService(newFakeRepo())
	owner := uuid.New()
	r, err := s.Create(context.Background(), owner, CreateRequest{Name: "P", Description: "d"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if r.OwnerID != owner || r.Name != "P" {
		t.Errorf("bad: %+v", r)
	}

	got, err := s.Get(context.Background(), owner, r.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.ID != r.ID {
		t.Error("ID mismatch")
	}
}

func TestProjectService_Get_ForbiddenForOther(t *testing.T) {
	s := NewService(newFakeRepo())
	owner := uuid.New()
	other := uuid.New()
	r, _ := s.Create(context.Background(), owner, CreateRequest{Name: "P"})
	_, err := s.Get(context.Background(), other, r.ID)
	if !errors.Is(err, httpx.ErrForbidden) {
		t.Errorf("err = %v, want ErrForbidden", err)
	}
}

func TestProjectService_List_OnlyOwn(t *testing.T) {
	s := NewService(newFakeRepo())
	a := uuid.New()
	b := uuid.New()
	_, _ = s.Create(context.Background(), a, CreateRequest{Name: "A1"})
	_, _ = s.Create(context.Background(), a, CreateRequest{Name: "A2"})
	_, _ = s.Create(context.Background(), b, CreateRequest{Name: "B1"})

	items, total, err := s.List(context.Background(), a, 10, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 2 || len(items) != 2 {
		t.Errorf("got %d/%d, want 2/2", len(items), total)
	}
}

func TestProjectService_Update_RequiresOwner(t *testing.T) {
	s := NewService(newFakeRepo())
	owner := uuid.New()
	r, _ := s.Create(context.Background(), owner, CreateRequest{Name: "P"})
	newName := "P2"
	_, err := s.Update(context.Background(), uuid.New(), r.ID, UpdateRequest{Name: &newName})
	if !errors.Is(err, httpx.ErrForbidden) {
		t.Errorf("err = %v, want ErrForbidden", err)
	}
}

func TestProjectService_Delete(t *testing.T) {
	s := NewService(newFakeRepo())
	owner := uuid.New()
	r, _ := s.Create(context.Background(), owner, CreateRequest{Name: "P"})
	if err := s.Delete(context.Background(), owner, r.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	_, err := s.Get(context.Background(), owner, r.ID)
	if !errors.Is(err, httpx.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
