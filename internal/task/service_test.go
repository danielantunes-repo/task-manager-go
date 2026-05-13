package task

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/project"
)

type fakeTaskRepo struct {
	items map[uuid.UUID]*Task
}

func newFakeTaskRepo() *fakeTaskRepo {
	return &fakeTaskRepo{items: map[uuid.UUID]*Task{}}
}

func (f *fakeTaskRepo) Create(_ context.Context, t *Task) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	f.items[t.ID] = t
	return nil
}
func (f *fakeTaskRepo) GetByID(_ context.Context, id uuid.UUID) (*Task, error) {
	if t, ok := f.items[id]; ok {
		return t, nil
	}
	return nil, httpx.ErrNotFound
}
func (f *fakeTaskRepo) ListByProject(_ context.Context, pid uuid.UUID, _ Filter, _, _ int) ([]Task, int64, error) {
	var out []Task
	for _, t := range f.items {
		if t.ProjectID == pid {
			out = append(out, *t)
		}
	}
	return out, int64(len(out)), nil
}
func (f *fakeTaskRepo) Update(_ context.Context, t *Task) error { f.items[t.ID] = t; return nil }
func (f *fakeTaskRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(f.items, id)
	return nil
}

type fakeProjRepo struct {
	items map[uuid.UUID]*project.Project
}

func newFakeProjRepo() *fakeProjRepo {
	return &fakeProjRepo{items: map[uuid.UUID]*project.Project{}}
}
func (f *fakeProjRepo) Create(_ context.Context, p *project.Project) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	f.items[p.ID] = p
	return nil
}
func (f *fakeProjRepo) GetByID(_ context.Context, id uuid.UUID) (*project.Project, error) {
	if p, ok := f.items[id]; ok {
		return p, nil
	}
	return nil, httpx.ErrNotFound
}
func (f *fakeProjRepo) ListByOwner(_ context.Context, _ uuid.UUID, _, _ int) ([]project.Project, int64, error) {
	return nil, 0, nil
}
func (f *fakeProjRepo) Update(_ context.Context, p *project.Project) error {
	f.items[p.ID] = p
	return nil
}
func (f *fakeProjRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(f.items, id)
	return nil
}

func setup(t *testing.T) (*Service, uuid.UUID, uuid.UUID) {
	t.Helper()
	owner := uuid.New()
	pr := newFakeProjRepo()
	pid := uuid.New()
	_ = pr.Create(context.Background(), &project.Project{ID: pid, OwnerID: owner, Name: "P"})
	s := NewService(newFakeTaskRepo(), pr)
	return s, owner, pid
}

func TestTaskService_Create_AndGet(t *testing.T) {
	s, owner, pid := setup(t)
	r, err := s.Create(context.Background(), owner, pid, CreateRequest{Title: "T"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := s.Get(context.Background(), owner, r.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Title != "T" {
		t.Errorf("Title = %q", got.Title)
	}
}

func TestTaskService_Create_ForbiddenForNonOwner(t *testing.T) {
	s, _, pid := setup(t)
	_, err := s.Create(context.Background(), uuid.New(), pid, CreateRequest{Title: "T"})
	if !errors.Is(err, httpx.ErrForbidden) {
		t.Errorf("err = %v, want ErrForbidden", err)
	}
}

func TestTaskService_Update_RequiresProjectOwner(t *testing.T) {
	s, owner, pid := setup(t)
	r, _ := s.Create(context.Background(), owner, pid, CreateRequest{Title: "T"})
	newTitle := "T2"
	_, err := s.Update(context.Background(), uuid.New(), r.ID, UpdateRequest{Title: &newTitle})
	if !errors.Is(err, httpx.ErrForbidden) {
		t.Errorf("err = %v, want ErrForbidden", err)
	}
}

func TestTaskService_Delete(t *testing.T) {
	s, owner, pid := setup(t)
	r, _ := s.Create(context.Background(), owner, pid, CreateRequest{Title: "T"})
	if err := s.Delete(context.Background(), owner, r.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}
