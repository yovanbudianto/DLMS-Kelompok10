package catalog

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func newTestConcept() *Concept {
	return New(NewMemoryStore())
}

func sampleBookInput() CreateBookInput {
	return CreateBookInput{
		ISBN:          "978-602-03-1234-5",
		Title:         "Algoritma dan Struktur Data",
		Author:        "Rinaldi Munir",
		Publisher:     "Informatika",
		PublishedYear: 2021,
		CallNumber:    "005.1 MUN a",
		Description:   "Buku pengantar algoritma.",
		TotalCopies:   3,
	}
}

func TestCreateBook_SuccessAndDefaults(t *testing.T) {
	ctx := context.Background()
	c := newTestConcept()

	tag, err := c.CreateTag(ctx, "Ilmu Komputer")
	if err != nil {
		t.Fatalf("CreateTag: %v", err)
	}
	if tag.Slug != "ilmu-komputer" {
		t.Fatalf("expected slug ilmu-komputer, got %q", tag.Slug)
	}

	in := sampleBookInput()
	in.TagIDs = []uuid.UUID{tag.ID}
	book, err := c.CreateBook(ctx, in)
	if err != nil {
		t.Fatalf("CreateBook: %v", err)
	}
	if book.CoverColor != "#1E4D3B" {
		t.Fatalf("expected default cover color #1E4D3B, got %q", book.CoverColor)
	}
	if book.AvailableCopies != 3 || book.TotalCopies != 3 {
		t.Fatalf("expected 3/3 copies, got %d/%d", book.AvailableCopies, book.TotalCopies)
	}
	if len(book.Tags) != 1 || book.Tags[0].ID != tag.ID {
		t.Fatalf("expected 1 tag attached, got %+v", book.Tags)
	}
}

func TestCreateBook_ValidationErrors(t *testing.T) {
	ctx := context.Background()
	c := newTestConcept()

	cases := []struct {
		name string
		mod  func(*CreateBookInput)
		want error
	}{
		{"short isbn", func(in *CreateBookInput) { in.ISBN = "123" }, ErrInvalidISBN},
		{"short title", func(in *CreateBookInput) { in.Title = "A" }, ErrInvalidTitle},
		{"short author", func(in *CreateBookInput) { in.Author = "X" }, ErrInvalidAuthor},
		{"invalid year", func(in *CreateBookInput) { in.PublishedYear = 1200 }, ErrInvalidYear},
		{"negative copies", func(in *CreateBookInput) { in.TotalCopies = -1 }, ErrInvalidCopies},
		{"too many copies", func(in *CreateBookInput) { in.TotalCopies = MaxTotalCopies + 1 }, ErrInvalidCopies},
		{"invalid color", func(in *CreateBookInput) { in.CoverColor = "red" }, ErrInvalidColor},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := sampleBookInput()
			tc.mod(&in)
			if _, err := c.CreateBook(ctx, in); !errors.Is(err, tc.want) {
				t.Fatalf("got err %v, want %v", err, tc.want)
			}
		})
	}
}

func TestCreateBook_DuplicateISBN(t *testing.T) {
	ctx := context.Background()
	c := newTestConcept()

	if _, err := c.CreateBook(ctx, sampleBookInput()); err != nil {
		t.Fatalf("first CreateBook: %v", err)
	}
	if _, err := c.CreateBook(ctx, sampleBookInput()); !errors.Is(err, ErrISBNExists) {
		t.Fatalf("expected ErrISBNExists, got %v", err)
	}
}

func TestUpdateBook_CopiesAndValidation(t *testing.T) {
	ctx := context.Background()
	c := newTestConcept()

	book, err := c.CreateBook(ctx, sampleBookInput())
	if err != nil {
		t.Fatalf("CreateBook: %v", err)
	}
	// Check out 2 copies so 1 remains available.
	if _, err := c.DecrementAvailable(ctx, book.ID); err != nil {
		t.Fatalf("DecrementAvailable 1: %v", err)
	}
	if _, err := c.DecrementAvailable(ctx, book.ID); err != nil {
		t.Fatalf("DecrementAvailable 2: %v", err)
	}

	// Reducing total below borrowed (2) must fail.
	tooFew := 1
	if _, err := c.UpdateBook(ctx, book.ID, UpdateBookInput{TotalCopies: &tooFew}); !errors.Is(err, ErrInvalidCopies) {
		t.Fatalf("expected ErrInvalidCopies, got %v", err)
	}

	// Increasing total to 5 should adjust available to 3.
	newTotal := 5
	newTitle := "Algoritma Edisi Revisi"
	newColor := "#224466"
	updated, err := c.UpdateBook(ctx, book.ID, UpdateBookInput{
		Title:       &newTitle,
		CoverColor:  &newColor,
		TotalCopies: &newTotal,
	})
	if err != nil {
		t.Fatalf("UpdateBook: %v", err)
	}
	if updated.TotalCopies != 5 || updated.AvailableCopies != 3 || updated.Title != newTitle {
		t.Fatalf("unexpected updated book: %+v", updated)
	}
}

func TestInventoryOperations_BorrowReturnLoseDelete(t *testing.T) {
	ctx := context.Background()
	c := newTestConcept()

	in := sampleBookInput()
	in.TotalCopies = 1
	book, err := c.CreateBook(ctx, in)
	if err != nil {
		t.Fatalf("CreateBook: %v", err)
	}

	if _, err := c.IncrementAvailable(ctx, book.ID); !errors.Is(err, ErrCopiesFull) {
		t.Fatalf("expected ErrCopiesFull, got %v", err)
	}
	if _, err := c.DecrementAvailable(ctx, book.ID); err != nil {
		t.Fatalf("DecrementAvailable: %v", err)
	}
	if _, err := c.DecrementAvailable(ctx, book.ID); !errors.Is(err, ErrNoAvailableCopies) {
		t.Fatalf("expected ErrNoAvailableCopies, got %v", err)
	}
	if err := c.DeleteBook(ctx, book.ID); !errors.Is(err, ErrBookHasCopiesOut) {
		t.Fatalf("expected ErrBookHasCopiesOut, got %v", err)
	}

	// Losing the checked-out copy reduces total to 0, allowing deletion.
	afterLost, err := c.RemoveLostCopy(ctx, book.ID)
	if err != nil {
		t.Fatalf("RemoveLostCopy: %v", err)
	}
	if afterLost.TotalCopies != 0 || afterLost.AvailableCopies != 0 {
		t.Fatalf("expected 0/0 copies, got %d/%d", afterLost.AvailableCopies, afterLost.TotalCopies)
	}
	if err := c.DeleteBook(ctx, book.ID); err != nil {
		t.Fatalf("DeleteBook after lost copy removed: %v", err)
	}
	if _, err := c.GetBook(ctx, book.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestListBooks_FilterSortAndRating(t *testing.T) {
	ctx := context.Background()
	c := newTestConcept()

	tag, _ := c.CreateTag(ctx, "Sastra")
	b1, _ := c.CreateBook(ctx, CreateBookInput{
		ISBN: "978-000-0000-01", Title: "Bumi Manusia", Author: "Pramoedya",
		PublishedYear: 1980, TotalCopies: 2, TagIDs: []uuid.UUID{tag.ID},
	})
	b2, _ := c.CreateBook(ctx, CreateBookInput{
		ISBN: "978-000-0000-02", Title: "Akar", Author: "Dee Lestari",
		PublishedYear: 2002, TotalCopies: 0,
	})

	if _, err := c.UpdateRatingSummary(ctx, b1.ID, 4.5, 2); err != nil {
		t.Fatalf("UpdateRatingSummary: %v", err)
	}
	if _, err := c.UpdateRatingSummary(ctx, b1.ID, 6.0, 1); err == nil {
		t.Fatalf("expected error for invalid rating summary")
	}

	res, err := c.ListBooks(ctx, ListFilter{TagSlug: tag.Slug, AvailableOnly: true, Sort: "rating"})
	if err != nil {
		t.Fatalf("ListBooks: %v", err)
	}
	if res.Total != 1 || res.Items[0].ID != b1.ID {
		t.Fatalf("expected only b1, got %+v", res)
	}

	byTitle, err := c.ListBooks(ctx, ListFilter{Sort: "title", Limit: 100})
	if err != nil {
		t.Fatalf("ListBooks by title: %v", err)
	}
	if byTitle.Limit != 50 || len(byTitle.Items) != 2 || byTitle.Items[0].ID != b2.ID {
		t.Fatalf("expected limit clamped to 50 and b2 first, got limit=%d items=%+v", byTitle.Limit, byTitle.Items)
	}

	restricted, err := c.ListBooks(ctx, ListFilter{RestrictIDs: true, OnlyIDs: []uuid.UUID{b2.ID}})
	if err != nil {
		t.Fatalf("ListBooks restricted: %v", err)
	}
	if restricted.Total != 1 || restricted.Items[0].ID != b2.ID {
		t.Fatalf("expected only b2, got %+v", restricted)
	}
}

func TestTags_ValidationAndDuplicate(t *testing.T) {
	ctx := context.Background()
	c := newTestConcept()

	if _, err := c.CreateTag(ctx, "A"); !errors.Is(err, ErrInvalidTagName) {
		t.Fatalf("expected ErrInvalidTagName, got %v", err)
	}
	if _, err := c.CreateTag(ctx, "!!!"); !errors.Is(err, ErrInvalidTagName) {
		t.Fatalf("expected ErrInvalidTagName for punctuation-only name, got %v", err)
	}
	t1, err := c.CreateTag(ctx, "Fiksi Ilmiah")
	if err != nil {
		t.Fatalf("CreateTag: %v", err)
	}
	if _, err := c.CreateTag(ctx, "fiksi ilmiah"); !errors.Is(err, ErrTagExists) {
		t.Fatalf("expected ErrTagExists, got %v", err)
	}
	tags, err := c.ListTags(ctx)
	if err != nil || len(tags) != 1 || tags[0].ID != t1.ID {
		t.Fatalf("unexpected ListTags result: %+v, err=%v", tags, err)
	}
}
