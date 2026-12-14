package review

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestUpsertReview_CreateAndUpdate(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())
	userID, bookID := uuid.New(), uuid.New()

	r1, err := c.UpsertReview(ctx, userID, bookID, 4, "  Bagus banget  ")
	if err != nil {
		t.Fatalf("UpsertReview 1: %v", err)
	}
	if r1.Rating != 4 || r1.Comment != "Bagus banget" {
		t.Fatalf("unexpected review: %+v", r1)
	}

	// Same user + book updates existing review instead of duplicating.
	r2, err := c.UpsertReview(ctx, userID, bookID, 5, "Luar biasa")
	if err != nil {
		t.Fatalf("UpsertReview 2: %v", err)
	}
	if r2.Rating != 5 || r2.Comment != "Luar biasa" {
		t.Fatalf("unexpected updated review: %+v", r2)
	}
	items, err := c.ListByBook(ctx, bookID)
	if err != nil || len(items) != 1 {
		t.Fatalf("expected 1 review after upsert, got %d err=%v", len(items), err)
	}
}

func TestUpsertReview_ValidationErrors(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())

	if _, err := c.UpsertReview(ctx, uuid.Nil, uuid.New(), 5, "ok"); !errors.Is(err, ErrInvalidIDs) {
		t.Fatalf("expected ErrInvalidIDs, got %v", err)
	}
	if _, err := c.UpsertReview(ctx, uuid.New(), uuid.New(), 0, "ok"); !errors.Is(err, ErrInvalidRating) {
		t.Fatalf("expected ErrInvalidRating for 0, got %v", err)
	}
	if _, err := c.UpsertReview(ctx, uuid.New(), uuid.New(), 6, "ok"); !errors.Is(err, ErrInvalidRating) {
		t.Fatalf("expected ErrInvalidRating for 6, got %v", err)
	}
	if _, err := c.UpsertReview(ctx, uuid.New(), uuid.New(), 4, strings.Repeat("x", 1501)); !errors.Is(err, ErrCommentTooLong) {
		t.Fatalf("expected ErrCommentTooLong, got %v", err)
	}
}

func TestGetBookRatingStats(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())
	bookID := uuid.New()

	empty, err := c.GetBookRatingStats(ctx, bookID)
	if err != nil || empty.Count != 0 || empty.Average != 0 {
		t.Fatalf("expected 0/0 stats, got %+v err=%v", empty, err)
	}

	_, _ = c.UpsertReview(ctx, uuid.New(), bookID, 5, "Mantap")
	_, _ = c.UpsertReview(ctx, uuid.New(), bookID, 4, "Bagus")
	_, _ = c.UpsertReview(ctx, uuid.New(), bookID, 4, "Oke")

	stats, err := c.GetBookRatingStats(ctx, bookID)
	if err != nil || stats.Count != 3 || stats.Average != 4.33 {
		t.Fatalf("expected count=3 avg=4.33, got %+v err=%v", stats, err)
	}
}

func TestGetAndDeleteReview(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())

	if _, err := c.GetReview(ctx, uuid.Nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if err := c.DeleteReview(ctx, uuid.Nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	r, _ := c.UpsertReview(ctx, uuid.New(), uuid.New(), 5, "Recommended")
	got, err := c.GetReview(ctx, r.ID)
	if err != nil || got.ID != r.ID {
		t.Fatalf("GetReview: %+v err=%v", got, err)
	}
	if err := c.DeleteReview(ctx, r.ID); err != nil {
		t.Fatalf("DeleteReview: %v", err)
	}
	if _, err := c.GetReview(ctx, r.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestRemoveAllForItem(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())
	bookID := uuid.New()

	_, _ = c.UpsertReview(ctx, uuid.New(), bookID, 5, "A")
	_, _ = c.UpsertReview(ctx, uuid.New(), bookID, 3, "B")

	if err := c.RemoveAllForItem(ctx, bookID); err != nil {
		t.Fatalf("RemoveAllForItem: %v", err)
	}
	items, err := c.ListByBook(ctx, bookID)
	if err != nil || len(items) != 0 {
		t.Fatalf("expected 0 reviews after cleanup, got %d err=%v", len(items), err)
	}
}
