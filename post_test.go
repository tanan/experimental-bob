package experimentalbob

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/tanan/experimental-bob/models"
)

// postSummary is a flattened view used to compare posts together with their
// preloaded author name, ignoring volatile fields (IDs, timestamps).
type postSummary struct {
	Title      string
	Body       string
	AuthorName string
}

func summarizePosts(t *testing.T, posts models.PostSlice) []postSummary {
	t.Helper()
	out := make([]postSummary, 0, len(posts))
	for _, p := range posts {
		if p.R.User == nil {
			t.Fatalf("post %q has nil R.User; preload did not populate the relation", p.Title)
		}
		out = append(out, postSummary{
			Title:      p.Title,
			Body:       p.Body,
			AuthorName: p.R.User.Name,
		})
	}
	return out
}

func TestFindAllPosts(t *testing.T) {
	ctx := context.Background()
	db := setupBob(ctx, t)

	posts, err := FindAllPosts(ctx, db)
	if err != nil {
		t.Fatalf("FindAllPosts: %v", err)
	}

	want := []postSummary{
		{Title: "Second post", Body: "More content", AuthorName: "Alice"},
		{Title: "Bob first", Body: "Bob says hi", AuthorName: "Bob"},
		{Title: "First post", Body: "Hello world", AuthorName: "Alice"},
	}
	if diff := cmp.Diff(want, summarizePosts(t, posts)); diff != "" {
		t.Fatalf("posts mismatch (-want +got):\n%s", diff)
	}
}

func TestFindPostsByUserID(t *testing.T) {
	ctx := context.Background()
	db := setupBob(ctx, t)

	posts, err := FindPostsByUserID(ctx, db, 1)
	if err != nil {
		t.Fatalf("FindPostsByUserID: %v", err)
	}

	want := []postSummary{
		{Title: "Second post", Body: "More content", AuthorName: "Alice"},
		{Title: "First post", Body: "Hello world", AuthorName: "Alice"},
	}
	if diff := cmp.Diff(want, summarizePosts(t, posts)); diff != "" {
		t.Fatalf("posts mismatch (-want +got):\n%s", diff)
	}
}
