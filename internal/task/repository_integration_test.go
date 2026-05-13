//go:build integration

package task_test

import (
	"context"
	"testing"

	"github.com/dapjw/taskmanager/internal/project"
	"github.com/dapjw/taskmanager/internal/task"
	"github.com/dapjw/taskmanager/internal/testhelpers"
	"github.com/dapjw/taskmanager/internal/user"
)

func TestTaskRepository_CRUDAndFilter(t *testing.T) {
	db := testhelpers.NewPostgresDB(t)
	ctx := context.Background()

	u := &user.User{Email: "o@x.com", Password: "h", Name: "O"}
	_ = user.NewRepository(db).Create(ctx, u)
	p := &project.Project{OwnerID: u.ID, Name: "P"}
	_ = project.NewRepository(db).Create(ctx, p)

	repo := task.NewRepository(db)
	for i, st := range []task.Status{task.StatusTodo, task.StatusInProgress, task.StatusDone} {
		_ = i
		if err := repo.Create(ctx, &task.Task{ProjectID: p.ID, Title: string(st), Status: st, Priority: task.PriorityMedium}); err != nil {
			t.Fatalf("create: %v", err)
		}
	}

	doneStatus := task.StatusDone
	items, total, err := repo.ListByProject(ctx, p.ID, task.Filter{Status: &doneStatus}, 10, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Errorf("got %d/%d, want 1/1", len(items), total)
	}
}
