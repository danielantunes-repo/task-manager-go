package comment

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/project"
	"github.com/dapjw/taskmanager/internal/task"
)

type fakeCommentRepo struct {
	items map[uuid.UUID]*Comment
}

func newFakeCommentRepo() *fakeCommentRepo {
	return &fakeCommentRepo{items: map[uuid.UUID]*Comment{}}
}
func (f *fakeCommentRepo) Create(_ context.Context, c *Comment) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	f.items[c.ID] = c
	return nil
}
func (f *fakeCommentRepo) GetByID(_ context.Context, id uuid.UUID) (*Comment, error) {
	if c, ok := f.items[id]; ok {
		return c, nil
	}
	return nil, httpx.ErrNotFound
}
func (f *fakeCommentRepo) ListByTask(_ context.Context, tid uuid.UUID, _, _ int) ([]Comment, int64, error) {
	var out []Comment
	for _, c := range f.items {
		if c.TaskID == tid {
			out = append(out, *c)
		}
	}
	return out, int64(len(out)), nil
}
func (f *fakeCommentRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(f.items, id)
	return nil
}

type fakeTaskRepo struct {
	items map[uuid.UUID]*task.Task
}

func newFakeTaskRepo() *fakeTaskRepo {
	return &fakeTaskRepo{items: map[uuid.UUID]*task.Task{}}
}
func (f *fakeTaskRepo) Create(_ context.Context, t *task.Task) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	f.items[t.ID] = t
	return nil
}
func (f *fakeTaskRepo) GetByID(_ context.Context, id uuid.UUID) (*task.Task, error) {
	if t, ok := f.items[id]; ok {
		return t, nil
	}
	return nil, httpx.ErrNotFound
}
func (f *fakeTaskRepo) ListByProject(_ context.Context, _ uuid.UUID, _ task.Filter, _, _ int) ([]task.Task, int64, error) {
	return nil, 0, nil
}
func (f *fakeTaskRepo) Update(_ context.Context, t *task.Task) error {
	f.items[t.ID] = t
	return nil
}
func (f *fakeTaskRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(f.items, id)
	return nil
}

type fakeProjectRepo struct {
	items map[uuid.UUID]*project.Project
}

func newFakeProjectRepo() *fakeProjectRepo {
	return &fakeProjectRepo{items: map[uuid.UUID]*project.Project{}}
}
func (f *fakeProjectRepo) Create(_ context.Context, p *project.Project) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	f.items[p.ID] = p
	return nil
}
func (f *fakeProjectRepo) GetByID(_ context.Context, id uuid.UUID) (*project.Project, error) {
	if p, ok := f.items[id]; ok {
		return p, nil
	}
	return nil, httpx.ErrNotFound
}
func (f *fakeProjectRepo) ListByOwner(_ context.Context, _ uuid.UUID, _, _ int) ([]project.Project, int64, error) {
	return nil, 0, nil
}
func (f *fakeProjectRepo) Update(_ context.Context, p *project.Project) error {
	f.items[p.ID] = p
	return nil
}
func (f *fakeProjectRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(f.items, id)
	return nil
}

func setup(t *testing.T) (*Service, uuid.UUID, uuid.UUID) {
	t.Helper()
	owner := uuid.New()
	pid := uuid.New()
	tid := uuid.New()
	pr := newFakeProjectRepo()
	_ = pr.Create(context.Background(), &project.Project{ID: pid, OwnerID: owner, Name: "P"})
	tr := newFakeTaskRepo()
	_ = tr.Create(context.Background(), &task.Task{ID: tid, ProjectID: pid, Title: "T"})
	s := NewService(newFakeCommentRepo(), tr, pr)
	return s, owner, tid
}

func TestCommentService_CreateList(t *testing.T) {
	s, owner, tid := setup(t)
	r, err := s.Create(context.Background(), owner, tid, CreateRequest{Body: "hello"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if r.Body != "hello" {
		t.Errorf("Body = %q", r.Body)
	}
	items, total, err := s.List(context.Background(), owner, tid, 10, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Errorf("got %d/%d", len(items), total)
	}
}

func TestCommentService_ForbiddenForNonOwner(t *testing.T) {
	s, _, tid := setup(t)
	_, err := s.Create(context.Background(), uuid.New(), tid, CreateRequest{Body: "x"})
	if !errors.Is(err, httpx.ErrForbidden) {
		t.Errorf("err = %v, want ErrForbidden", err)
	}
}

func TestCommentService_DeleteOnlyByAuthor(t *testing.T) {
	s, owner, tid := setup(t)
	r, _ := s.Create(context.Background(), owner, tid, CreateRequest{Body: "x"})
	if err := s.Delete(context.Background(), owner, r.ID); err != nil {
		t.Fatalf("Delete by author: %v", err)
	}
}

func TestCommentService_Delete_ForbiddenForNonAuthor(t *testing.T) {
	s, owner, tid := setup(t)
	r, _ := s.Create(context.Background(), owner, tid, CreateRequest{Body: "x"})
	err := s.Delete(context.Background(), uuid.New(), r.ID)
	if !errors.Is(err, httpx.ErrForbidden) {
		t.Errorf("err = %v, want ErrForbidden", err)
	}
}
