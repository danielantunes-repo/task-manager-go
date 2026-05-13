//go:build integration

package user_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/testhelpers"
	"github.com/dapjw/taskmanager/internal/user"
)

func TestUserRepository_CreateAndGet(t *testing.T) {
	db := testhelpers.NewPostgresDB(t)
	repo := user.NewRepository(db)
	ctx := context.Background()

	u := &user.User{Email: "a@b.com", Password: "hashed", Name: "Alice"}
	if err := repo.Create(ctx, u); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if u.ID == uuid.Nil {
		t.Fatal("ID not assigned")
	}

	got, err := repo.GetByID(ctx, u.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Email != "a@b.com" {
		t.Errorf("Email = %q", got.Email)
	}

	got2, err := repo.GetByEmail(ctx, "a@b.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if got2.ID != u.ID {
		t.Errorf("ID mismatch")
	}
}

func TestUserRepository_GetByEmail_NotFound(t *testing.T) {
	db := testhelpers.NewPostgresDB(t)
	repo := user.NewRepository(db)
	_, err := repo.GetByEmail(context.Background(), "nope@x.com")
	if err == nil || err.Error() != httpx.ErrNotFound.Error() {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
