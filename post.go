package experimentalbob

import (
	"context"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/tanan/experimental-bob/models"
)

// FindAllPosts returns every row from the posts table ordered by updated_at
// descending, with the author preloaded into .R.User so users.name is
// available without a second query.
func FindAllPosts(ctx context.Context, db bob.Executor) (models.PostSlice, error) {
	return models.Posts.Query(
		models.Preload.Post.User(),
		sm.OrderBy(models.Posts.Columns.UpdatedAt).Desc(),
	).All(ctx, db)
}

// FindPostsByUserID returns posts authored by the given user id ordered by
// updated_at descending, with the author preloaded into .R.User.
func FindPostsByUserID(ctx context.Context, db bob.Executor, userID int64) (models.PostSlice, error) {
	return models.Posts.Query(
		models.SelectWhere.Posts.UserID.EQ(userID),
		models.Preload.Post.User(),
		sm.OrderBy(models.Posts.Columns.UpdatedAt).Desc(),
	).All(ctx, db)
}
