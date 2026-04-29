package experimentalbob

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/tanan/experimental-bob/models"
)

func TestFindAllUsers(t *testing.T) {
	ctx := context.Background()
	db := setupBob(ctx, t)

	got, err := FindAllUsers(ctx, db)
	if err != nil {
		t.Fatalf("FindAllUsers: %v", err)
	}

	want := models.UserSlice{
		{Email: "alice@example.com", Name: "Alice"},
		{Email: "bob@example.com", Name: "Bob"},
	}

	opts := cmp.Options{
		cmpopts.IgnoreFields(models.User{}, "ID", "CreatedAt"),
	}
	if diff := cmp.Diff(want, got, opts); diff != "" {
		t.Fatalf("users mismatch (-want +got):\n%s", diff)
	}
}

func TestFindUserByEmail(t *testing.T) {
	ctx := context.Background()
	db := setupBob(ctx, t)

	got, err := FindUserByEmail(ctx, db, "alice@example.com")
	if err != nil {
		t.Fatalf("FindUserByEmail: %v", err)
	}

	want := &models.User{Email: "alice@example.com", Name: "Alice"}

	opts := cmp.Options{
		cmpopts.IgnoreFields(models.User{}, "ID", "CreatedAt"),
	}
	if diff := cmp.Diff(want, got, opts); diff != "" {
		t.Fatalf("user mismatch (-want +got):\n%s", diff)
	}
}
