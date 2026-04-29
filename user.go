package experimentalbob

import (
	"context"

	"github.com/stephenafamo/bob"

	"github.com/tanan/experimental-bob/models"
)

// FindAllUsers returns every row from the users table.
func FindAllUsers(ctx context.Context, db bob.Executor) (models.UserSlice, error) {
	return models.Users.Query().All(ctx, db)
}

// FindUserByEmail returns the user whose email matches the given value.
func FindUserByEmail(ctx context.Context, db bob.Executor, email string) (*models.User, error) {
	return models.Users.Query(models.SelectWhere.Users.Email.EQ(email)).One(ctx, db)
}
