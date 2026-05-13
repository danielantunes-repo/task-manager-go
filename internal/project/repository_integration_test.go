//go:build integration

package project_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/project"
	"github.com/dapjw/taskmanager/internal/testhelpers"
	"github.com/dapjw/taskmanager/internal/user"
)

func TestProjectRepository_CRUD(t *testing.T) {
	db := testhelpers.NewPostgresDB(t)

	// create a user (FK constraint)
	uRepo := user.NewRepository(db)
	u := &user.User{Email: "o@x.com", Password: "h", Name: "Owner"}
	if err := uRepo.Create(context.Background(), u); err != nil {
		t.Fatalf("create user: %v", err)
	}

	repo := project.NewRepository(db)
	ctx := context.Background()

	p := &project.Project{OwnerID: u.ID, Name: "P1", Description: "d"}
	if err := repo.Create(ctx, p); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if p.ID == uuid.Nil {
		t.Fatal("ID not assigned")
	}

	got, err := repo.GetByID(ctx, p.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != "P1" {
		t.Errorf("Name = %q", got.Name)
	}

	items, total, err := repo.ListByOwner(ctx, u.ID, 10, 0)
	if err != nil {
		t.Fatalf("ListByOwner: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Errorf("got total=%d len=%d, want 1/1", total, len(items))
	}

	got.Name = "P1 updated"
	if err := repo.Update(ctx, got); err != nil {
		t.Fatalf("Update: %v", err)
	}

	if err := repo.Delete(ctx, p.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := repo.GetByID(ctx, p.ID); err == nil {
		t.Error("expected not found after delete")
	}
}
