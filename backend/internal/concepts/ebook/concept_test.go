package ebook

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func samplePDF() []byte {
	return []byte("%PDF-1.4\n" + strings.Repeat("0123456789", 120) + "\n%%EOF\n")
}

func TestValidPDF(t *testing.T) {
	if !ValidPDF(samplePDF()) {
		t.Fatalf("expected samplePDF to be valid")
	}
	if ValidPDF([]byte("%PDF-1.4\n%%EOF")) {
		t.Fatalf("expected tiny PDF (<1KiB) to be invalid")
	}
	if ValidPDF([]byte("not a pdf " + strings.Repeat("x", 1200))) {
		t.Fatalf("expected non-PDF bytes to be invalid")
	}
	if ValidPDF([]byte("%PDF-1.4\n" + strings.Repeat("x", 1200))) {
		t.Fatalf("expected PDF without %%EOF to be invalid")
	}
}

func TestUpload_SuccessAndNameSanitization(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())
	bookID, uploader := uuid.New(), uuid.New()

	info, err := c.Upload(ctx, bookID, uploader, `..\..\materi kuliah "bab 1"`, samplePDF())
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	if info.BookID != bookID || info.SizeBytes != len(samplePDF()) {
		t.Fatalf("unexpected info: %+v", info)
	}
	if !strings.HasSuffix(info.FileName, ".pdf") || strings.ContainsAny(info.FileName, `/\"`) {
		t.Fatalf("filename not sanitized properly: %q", info.FileName)
	}
}

func TestUpload_ValidationErrors(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())

	if _, err := c.Upload(ctx, uuid.Nil, uuid.New(), "a.pdf", samplePDF()); !errors.Is(err, ErrInvalidIDs) {
		t.Fatalf("expected ErrInvalidIDs, got %v", err)
	}
	if _, err := c.Upload(ctx, uuid.New(), uuid.Nil, "a.pdf", samplePDF()); !errors.Is(err, ErrInvalidIDs) {
		t.Fatalf("expected ErrInvalidIDs, got %v", err)
	}
	if _, err := c.Upload(ctx, uuid.New(), uuid.New(), "bad.pdf", []byte("invalid")); !errors.Is(err, ErrInvalidFile) {
		t.Fatalf("expected ErrInvalidFile, got %v", err)
	}
}

func TestOpenFindAndBookIDs(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())
	bookID, uploader := uuid.New(), uuid.New()

	found, err := c.Find(ctx, bookID)
	if err != nil || found != nil {
		t.Fatalf("expected nil when absent, got %+v err=%v", found, err)
	}

	if _, err := c.Upload(ctx, bookID, uploader, "panduan.pdf", samplePDF()); err != nil {
		t.Fatalf("Upload: %v", err)
	}
	found, err = c.Find(ctx, bookID)
	if err != nil || found == nil || found.FileName != "panduan.pdf" {
		t.Fatalf("unexpected Find result: %+v err=%v", found, err)
	}
	doc, err := c.Open(ctx, bookID)
	if err != nil || len(doc.Content) != len(samplePDF()) {
		t.Fatalf("unexpected Open result: len=%d err=%v", len(doc.Content), err)
	}
	ids, err := c.BookIDs(ctx)
	if err != nil || len(ids) != 1 || ids[0] != bookID {
		t.Fatalf("unexpected BookIDs: %+v err=%v", ids, err)
	}
}

func TestRemoveAndRemoveIfAny(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())
	bookID := uuid.New()

	if err := c.RemoveIfAny(ctx, bookID); err != nil {
		t.Fatalf("RemoveIfAny on missing book should succeed, got %v", err)
	}
	if err := c.Remove(ctx, bookID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	_, _ = c.Upload(ctx, bookID, uuid.New(), "buku.pdf", samplePDF())
	if err := c.Remove(ctx, bookID); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, err := c.Open(ctx, bookID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after Remove, got %v", err)
	}
}
