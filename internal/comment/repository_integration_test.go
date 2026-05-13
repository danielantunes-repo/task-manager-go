//go:build integration

package comment_test

import (
	"context"
	"testing"

	"github.com/dapjw/taskmanager/internal/comment"
	"github.com/dapjw/taskmanager/internal/project"
	"github.com/dapjw/taskmanager/internal/task"
	"github.com/dapjw/taskmanager/internal/testhelpers"
	"github.com/dapjw/taskmanager/internal/user"
)

func TestCommentRepository_CRUD(t *testing.T) {
	db := testhelpers.NewPostgresDB(t)
	ctx := context.Background()

	u := &user.User{Email: "o@x.com", Password: "h", Name: "O"}
	_ = user.NewRepository(db).Create(ctx, u)
	p := &project.Project{OwnerID: u.ID, Name: "P"}
	_ = project.NewRepository(db).Create(ctx, p)
	tk := &task.Task{ProjectID: p.ID, Title: "T", Status: task.StatusTodo, Priority: task.PriorityMedium}
	_ = task.NewRepository(db).Create(ctx, tk)

	repo := comment.NewRepository(db)
	c := &comment.Comment{TaskID: tk.ID, AuthorID: u.ID, Body: "hi"}
	if err := repo.Create(ctx, c); err != nil {
		t.Fatalf("create: %v", err)
	}
	items, total, err := repo.ListByTask(ctx, tk.ID, 10, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Errorf("got %d/%d", len(items), total)
	}
	if err := repo.Delete(ctx, c.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
}
