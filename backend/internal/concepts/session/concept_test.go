package session

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCreateAndValidate(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore(), 2*time.Hour)
	userID := uuid.New()

	if _, err := c.Create(ctx, uuid.Nil); !errors.Is(err, ErrInvalidUserID) {
		t.Fatalf("expected ErrInvalidUserID, got %v", err)
	}

	created, err := c.Create(ctx, userID)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.RawToken == "" || created.Session.CSRFToken == "" || created.Session.UserID != userID {
		t.Fatalf("unexpected created session: %+v", created)
	}

	valid, err := c.Validate(ctx, created.RawToken)
	if err != nil || valid.ID != created.Session.ID {
		t.Fatalf("Validate: %+v err=%v", valid, err)
	}
	if _, err := c.Validate(ctx, ""); !errors.Is(err, ErrEmptyToken) {
		t.Fatalf("expected ErrEmptyToken, got %v", err)
	}
	if _, err := c.Validate(ctx, "unknown-token"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestValidate_ExpiredSession(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	clock := base
	c := New(NewMemoryStore(), time.Hour)
	c.now = func() time.Time { return clock }

	created, _ := c.Create(ctx, uuid.New())
	clock = base.Add(2 * time.Hour)

	if _, err := c.Validate(ctx, created.RawToken); !errors.Is(err, ErrExpired) {
		t.Fatalf("expected ErrExpired, got %v", err)
	}
}

func TestRevokeSingleSession(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore(), time.Hour)

	if err := c.Revoke(ctx, ""); !errors.Is(err, ErrEmptyToken) {
		t.Fatalf("expected ErrEmptyToken, got %v", err)
	}
	created, _ := c.Create(ctx, uuid.New())
	if err := c.Revoke(ctx, created.RawToken); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if _, err := c.Validate(ctx, created.RawToken); !errors.Is(err, ErrRevoked) {
		t.Fatalf("expected ErrRevoked, got %v", err)
	}
}

func TestRevokeAllForUser(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore(), time.Hour)
	u1, u2 := uuid.New(), uuid.New()

	if err := c.RevokeAllForUser(ctx, uuid.Nil); !errors.Is(err, ErrInvalidUserID) {
		t.Fatalf("expected ErrInvalidUserID, got %v", err)
	}
	s1a, _ := c.Create(ctx, u1)
	s1b, _ := c.Create(ctx, u1)
	s2, _ := c.Create(ctx, u2)

	if err := c.RevokeAllForUser(ctx, u1); err != nil {
		t.Fatalf("RevokeAllForUser: %v", err)
	}
	if _, err := c.Validate(ctx, s1a.RawToken); !errors.Is(err, ErrRevoked) {
		t.Fatalf("expected s1a revoked, got %v", err)
	}
	if _, err := c.Validate(ctx, s1b.RawToken); !errors.Is(err, ErrRevoked) {
		t.Fatalf("expected s1b revoked, got %v", err)
	}
	if _, err := c.Validate(ctx, s2.RawToken); err != nil {
		t.Fatalf("other user's session should stay valid, got %v", err)
	}
}

func TestCleanupExpired(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	clock := base
	c := New(NewMemoryStore(), 0) // default 7 days
	c.now = func() time.Time { return clock }

	s1, _ := c.Create(ctx, uuid.New())
	clock = base.Add(8 * 24 * time.Hour)
	s2, _ := c.Create(ctx, uuid.New())

	removed, err := c.CleanupExpired(ctx)
	if err != nil || removed != 1 {
		t.Fatalf("expected 1 expired session removed, got %d err=%v", removed, err)
	}
	if _, err := c.Validate(ctx, s1.RawToken); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected s1 deleted, got %v", err)
	}
	if _, err := c.Validate(ctx, s2.RawToken); err != nil {
		t.Fatalf("expected s2 still valid, got %v", err)
	}
}
