package reservation

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func newTestConcept(now time.Time) (*Concept, *time.Time) {
	c := New(NewMemoryStore())
	clock := now
	c.now = func() time.Time { return clock }
	return c, &clock
}

func TestCreate_QueueOrderDuplicateAndLimit(t *testing.T) {
	ctx := context.Background()
	c, _ := newTestConcept(time.Now().UTC())

	if _, err := c.Create(ctx, uuid.Nil, uuid.New()); !errors.Is(err, ErrInvalidIDs) {
		t.Fatalf("expected ErrInvalidIDs, got %v", err)
	}

	bookID := uuid.New()
	u1, u2 := uuid.New(), uuid.New()
	r1, err := c.Create(ctx, u1, bookID)
	if err != nil || r1.QueuePosition != 1 || r1.Status != StatusWaiting {
		t.Fatalf("unexpected r1: %+v err=%v", r1, err)
	}
	if _, err := c.Create(ctx, u1, bookID); !errors.Is(err, ErrAlreadyReserved) {
		t.Fatalf("expected ErrAlreadyReserved, got %v", err)
	}
	r2, err := c.Create(ctx, u2, bookID)
	if err != nil || r2.QueuePosition != 2 {
		t.Fatalf("expected queue position 2, got %+v err=%v", r2, err)
	}

	// User max active reservations = 3.
	for i := 1; i < MaxActiveReservations; i++ {
		if _, err := c.Create(ctx, u1, uuid.New()); err != nil {
			t.Fatalf("Create %d: %v", i+1, err)
		}
	}
	if _, err := c.Create(ctx, u1, uuid.New()); !errors.Is(err, ErrReservationLimitReached) {
		t.Fatalf("expected ErrReservationLimitReached, got %v", err)
	}
}

func TestPromoteAndClaim(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	c, _ := newTestConcept(base)

	bookID := uuid.New()
	u1, u2 := uuid.New(), uuid.New()
	r1, _ := c.Create(ctx, u1, bookID)
	r2, _ := c.Create(ctx, u2, bookID)

	// Cannot claim while still waiting.
	if _, err := c.Claim(ctx, r1.ID); !errors.Is(err, ErrNotClaimable) {
		t.Fatalf("expected ErrNotClaimable for waiting hold, got %v", err)
	}

	promoted, err := c.PromoteNextInQueue(ctx, bookID)
	if err != nil || promoted == nil || promoted.ID != r1.ID || promoted.Status != StatusReady {
		t.Fatalf("PromoteNextInQueue: %+v err=%v", promoted, err)
	}
	claimed, err := c.Claim(ctx, r1.ID)
	if err != nil || claimed.Status != StatusClaimed || claimed.QueuePosition != 0 {
		t.Fatalf("Claim: %+v err=%v", claimed, err)
	}

	// Next user should still be promotable.
	promoted2, err := c.PromoteNextInQueue(ctx, bookID)
	if err != nil || promoted2 == nil || promoted2.ID != r2.ID {
		t.Fatalf("PromoteNextInQueue 2: %+v err=%v", promoted2, err)
	}
}

func TestExpiredReadyAndClaimRejected(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	c, clock := newTestConcept(base)

	bookID := uuid.New()
	r1, _ := c.Create(ctx, uuid.New(), bookID)
	_, _ = c.PromoteNextInQueue(ctx, bookID)

	expired, err := c.ListExpiredReady(ctx)
	if err != nil || len(expired) != 0 {
		t.Fatalf("expected 0 expired holds initially, got %d err=%v", len(expired), err)
	}

	// Advance past 48-hour claim window.
	*clock = base.Add(HoldClaimWindow + time.Minute)
	expired, err = c.ListExpiredReady(ctx)
	if err != nil || len(expired) != 1 || expired[0].ID != r1.ID {
		t.Fatalf("expected r1 expired, got %+v err=%v", expired, err)
	}
	if _, err := c.Claim(ctx, r1.ID); !errors.Is(err, ErrNotClaimable) {
		t.Fatalf("expected ErrNotClaimable for expired hold, got %v", err)
	}
}

func TestCancelAndRebalance(t *testing.T) {
	ctx := context.Background()
	c, _ := newTestConcept(time.Now().UTC())

	bookID := uuid.New()
	r1, _ := c.Create(ctx, uuid.New(), bookID)
	r2, _ := c.Create(ctx, uuid.New(), bookID)

	cancelled, err := c.Cancel(ctx, r1.ID)
	if err != nil || cancelled.Status != StatusCancelled {
		t.Fatalf("Cancel: %+v err=%v", cancelled, err)
	}
	if _, err := c.Cancel(ctx, r1.ID); !errors.Is(err, ErrNotCancellable) {
		t.Fatalf("expected ErrNotCancellable on second cancel, got %v", err)
	}

	after, err := c.Get(ctx, r2.ID)
	if err != nil || after.QueuePosition != 1 {
		t.Fatalf("expected r2 rebalanced to pos 1, got %+v err=%v", after, err)
	}
}

func TestListCountAndRemoveAllForItem(t *testing.T) {
	ctx := context.Background()
	c, _ := newTestConcept(time.Now().UTC())

	bookID, userID := uuid.New(), uuid.New()
	_, _ = c.Create(ctx, userID, bookID)

	if _, err := c.List(ctx, ListFilter{Status: "invalid"}); !errors.Is(err, ErrInvalidStatus) {
		t.Fatalf("expected ErrInvalidStatus, got %v", err)
	}
	open, err := c.GetOpenForUserAndBook(ctx, userID, bookID)
	if err != nil || open == nil {
		t.Fatalf("GetOpenForUserAndBook: %+v err=%v", open, err)
	}
	cnt, err := c.CountWaitingForBook(ctx, bookID)
	if err != nil || cnt != 1 {
		t.Fatalf("expected count 1, got %d err=%v", cnt, err)
	}
	if err := c.RemoveAllForItem(ctx, bookID); err != nil {
		t.Fatalf("RemoveAllForItem: %v", err)
	}
	list, err := c.List(ctx, ListFilter{UserID: &userID})
	if err != nil || len(list) != 0 {
		t.Fatalf("expected 0 reservations after RemoveAllForItem, got %+v err=%v", list, err)
	}
}
