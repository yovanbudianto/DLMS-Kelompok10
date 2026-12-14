package readinglist

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestCreateAndGetList(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())
	owner := uuid.New()

	if _, err := c.CreateList(ctx, uuid.Nil, "Favorit", "", false); !errors.Is(err, ErrInvalidUserID) {
		t.Fatalf("expected ErrInvalidUserID, got %v", err)
	}
	if _, err := c.CreateList(ctx, owner, "A", "", false); !errors.Is(err, ErrInvalidTitle) {
		t.Fatalf("expected ErrInvalidTitle, got %v", err)
	}

	rl, err := c.CreateList(ctx, owner, "Bacaan Semester 1", "Daftar wajib", false)
	if err != nil {
		t.Fatalf("CreateList: %v", err)
	}
	got, err := c.GetList(ctx, rl.ID)
	if err != nil || got.Title != "Bacaan Semester 1" {
		t.Fatalf("GetList: %+v err=%v", got, err)
	}
	// Duplicate title within 2 minutes must be rejected.
	if _, err := c.CreateList(ctx, owner, "Bacaan Semester 1", "", false); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("expected ErrDuplicate, got %v", err)
	}
}

func TestUpdateList_OwnershipAndValidation(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())
	owner, stranger := uuid.New(), uuid.New()

	rl, _ := c.CreateList(ctx, owner, "Daftar Lama", "", false)
	newTitle := "Daftar Baru"
	isPub := true
	if _, err := c.UpdateList(ctx, stranger, rl.ID, UpdateInput{Title: &newTitle}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
	short := "X"
	if _, err := c.UpdateList(ctx, owner, rl.ID, UpdateInput{Title: &short}); !errors.Is(err, ErrInvalidTitle) {
		t.Fatalf("expected ErrInvalidTitle, got %v", err)
	}
	updated, err := c.UpdateList(ctx, owner, rl.ID, UpdateInput{Title: &newTitle, IsPublic: &isPub})
	if err != nil || updated.Title != newTitle || !updated.IsPublic {
		t.Fatalf("UpdateList failed: %+v err=%v", updated, err)
	}
}

func TestDeleteList_OwnerAndAdmin(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())
	owner, stranger := uuid.New(), uuid.New()

	rl, _ := c.CreateList(ctx, owner, "Untuk Dihapus", "", false)
	if err := c.DeleteList(ctx, stranger, rl.ID, false); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
	if err := c.DeleteList(ctx, stranger, rl.ID, true); err != nil {
		t.Fatalf("admin delete should succeed, got %v", err)
	}
	if _, err := c.GetList(ctx, rl.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestItems_AddRemoveAndRemoveEverywhere(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())
	owner, stranger := uuid.New(), uuid.New()
	bookID := uuid.New()

	rl, _ := c.CreateList(ctx, owner, "Referensi", "", false)
	if _, err := c.AddItem(ctx, stranger, rl.ID, bookID, "bagus"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
	if _, err := c.AddItem(ctx, owner, rl.ID, uuid.Nil, ""); !errors.Is(err, ErrInvalidBookID) {
		t.Fatalf("expected ErrInvalidBookID, got %v", err)
	}
	if _, err := c.AddItem(ctx, owner, rl.ID, bookID, strings.Repeat("a", 501)); !errors.Is(err, ErrNoteTooLong) {
		t.Fatalf("expected ErrNoteTooLong, got %v", err)
	}

	item, err := c.AddItem(ctx, owner, rl.ID, bookID, "bab 3 penting")
	if err != nil || item.BookID != bookID {
		t.Fatalf("AddItem: %+v err=%v", item, err)
	}
	items, err := c.ListItems(ctx, rl.ID)
	if err != nil || len(items) != 1 {
		t.Fatalf("ListItems: %+v err=%v", items, err)
	}
	if err := c.RemoveItem(ctx, stranger, rl.ID, bookID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden on RemoveItem, got %v", err)
	}
	if err := c.RemoveItemEverywhere(ctx, bookID); err != nil {
		t.Fatalf("RemoveItemEverywhere: %v", err)
	}
	items, _ = c.ListItems(ctx, rl.ID)
	if len(items) != 0 {
		t.Fatalf("expected 0 items after RemoveItemEverywhere, got %d", len(items))
	}
}

func TestListAccessible_PrivateAndPublic(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())
	u1, u2 := uuid.New(), uuid.New()

	_, _ = c.CreateList(ctx, u1, "Pribadi U1", "", false)
	_, _ = c.CreateList(ctx, u2, "Rekomendasi Publik", "", true)
	_, _ = c.CreateList(ctx, u2, "Pribadi U2", "", false)

	lists, err := c.ListAccessible(ctx, u1)
	if err != nil || len(lists) != 2 {
		t.Fatalf("expected 2 accessible lists for u1 (own private + u2 public), got %d err=%v", len(lists), err)
	}
}
