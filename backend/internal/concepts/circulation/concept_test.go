package circulation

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

func TestRequestConfirmAndReturn_OnTimeAndLate(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	c, clock := newTestConcept(base)

	userID, bookID := uuid.New(), uuid.New()
	pending, err := c.RequestLoan(ctx, userID, bookID)
	if err != nil {
		t.Fatalf("RequestLoan: %v", err)
	}
	if pending.Status != StatusPending {
		t.Fatalf("expected pending, got %s", pending.Status)
	}
	has, err := c.HasBorrowed(ctx, userID, bookID)
	if err != nil || has {
		t.Fatalf("pending request must not count as HasBorrowed, got has=%v err=%v", has, err)
	}

	active, err := c.ConfirmHandover(ctx, pending.ID, 7)
	if err != nil {
		t.Fatalf("ConfirmHandover: %v", err)
	}
	if active.Status != StatusActive {
		t.Fatalf("expected active, got %s", active.Status)
	}
	has, err = c.HasBorrowed(ctx, userID, bookID)
	if err != nil || !has {
		t.Fatalf("active loan must count as HasBorrowed, got has=%v err=%v", has, err)
	}

	// Advance 10 days -> 3 days late -> fine = 3 * 3000 = 9000.
	*clock = base.Add(10 * 24 * time.Hour)
	eff, err := c.GetLoan(ctx, active.ID)
	if err != nil {
		t.Fatalf("GetLoan: %v", err)
	}
	if eff.Status != StatusOverdue || eff.LateDays != 3 || eff.FineAmount != 3*DailyFineIDR {
		t.Fatalf("expected overdue 3d fine 9000, got status=%s late=%d fine=%d", eff.Status, eff.LateDays, eff.FineAmount)
	}

	returned, err := c.MarkReturned(ctx, active.ID)
	if err != nil {
		t.Fatalf("MarkReturned: %v", err)
	}
	if returned.Status != StatusReturned || returned.LateDays != 3 || returned.FineAmount != 9000 || returned.ReturnedAt == nil {
		t.Fatalf("unexpected returned loan: %+v", returned)
	}
	if _, err := c.MarkReturned(ctx, active.ID); !errors.Is(err, ErrAlreadyReturned) {
		t.Fatalf("expected ErrAlreadyReturned, got %v", err)
	}
}

func TestRequestLoan_DuplicateAndMaxLimit(t *testing.T) {
	ctx := context.Background()
	c, _ := newTestConcept(time.Now().UTC())

	if _, err := c.RequestLoan(ctx, uuid.Nil, uuid.New()); !errors.Is(err, ErrInvalidIDs) {
		t.Fatalf("expected ErrInvalidIDs, got %v", err)
	}

	userID := uuid.New()
	firstBook := uuid.New()
	if _, err := c.RequestLoan(ctx, userID, firstBook); err != nil {
		t.Fatalf("RequestLoan 1: %v", err)
	}
	if _, err := c.RequestLoan(ctx, userID, firstBook); !errors.Is(err, ErrAlreadyBorrowed) {
		t.Fatalf("expected ErrAlreadyBorrowed, got %v", err)
	}
	for i := 1; i < MaxActiveLoans; i++ {
		if _, err := c.RequestLoan(ctx, userID, uuid.New()); err != nil {
			t.Fatalf("RequestLoan %d: %v", i+1, err)
		}
	}
	if _, err := c.RequestLoan(ctx, userID, uuid.New()); !errors.Is(err, ErrLoanLimitReached) {
		t.Fatalf("expected ErrLoanLimitReached, got %v", err)
	}
}

func TestRejectLoan(t *testing.T) {
	ctx := context.Background()
	c, _ := newTestConcept(time.Now().UTC())

	loan, err := c.RequestLoan(ctx, uuid.New(), uuid.New())
	if err != nil {
		t.Fatalf("RequestLoan: %v", err)
	}
	rejected, err := c.RejectLoan(ctx, loan.ID)
	if err != nil {
		t.Fatalf("RejectLoan: %v", err)
	}
	if rejected.Status != StatusRejected {
		t.Fatalf("expected rejected, got %s", rejected.Status)
	}
	if _, err := c.ConfirmHandover(ctx, loan.ID, 7); !errors.Is(err, ErrNotPending) {
		t.Fatalf("expected ErrNotPending, got %v", err)
	}
}

func TestRenewLoan_Rules(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	c, clock := newTestConcept(base)

	loan, err := c.CreateLoan(ctx, uuid.New(), uuid.New(), 7)
	if err != nil {
		t.Fatalf("CreateLoan: %v", err)
	}
	renewed, err := c.RenewLoan(ctx, loan.ID, 7)
	if err != nil {
		t.Fatalf("RenewLoan 1: %v", err)
	}
	if renewed.RenewCount != 1 || !renewed.DueAt.Equal(base.Add(14*24*time.Hour)) {
		t.Fatalf("unexpected renewed loan: %+v", renewed)
	}
	if _, err := c.RenewLoan(ctx, loan.ID, 7); !errors.Is(err, ErrMaxRenewals) {
		t.Fatalf("expected ErrMaxRenewals, got %v", err)
	}

	// Overdue loan cannot be renewed.
	loan2, _ := c.CreateLoan(ctx, uuid.New(), uuid.New(), 7)
	*clock = base.Add(8 * 24 * time.Hour)
	if _, err := c.RenewLoan(ctx, loan2.ID, 7); !errors.Is(err, ErrCannotRenewOverdue) {
		t.Fatalf("expected ErrCannotRenewOverdue, got %v", err)
	}
}

func TestRecordIncident_DamagedLostAndSettle(t *testing.T) {
	ctx := context.Background()
	c, _ := newTestConcept(time.Now().UTC())

	// Damaged book stays active until returned.
	l1, _ := c.CreateLoan(ctx, uuid.New(), uuid.New(), 7)
	if _, err := c.RecordIncident(ctx, l1.ID, "other", "", nil); !errors.Is(err, ErrInvalidIncident) {
		t.Fatalf("expected ErrInvalidIncident, got %v", err)
	}
	badAmt := -5
	if _, err := c.RecordIncident(ctx, l1.ID, IncidentDamaged, "sobek", &badAmt); !errors.Is(err, ErrInvalidCompAmount) {
		t.Fatalf("expected ErrInvalidCompAmount, got %v", err)
	}
	override := 25000
	damaged, err := c.RecordIncident(ctx, l1.ID, IncidentDamaged, "sampul sobek", &override)
	if err != nil {
		t.Fatalf("RecordIncident damaged: %v", err)
	}
	if damaged.Status != StatusActive || damaged.FinalCompensation != 25000 || damaged.CompensationStatus != CompPending {
		t.Fatalf("unexpected damaged loan: %+v", damaged)
	}
	if _, err := c.RecordIncident(ctx, l1.ID, IncidentDamaged, "again", nil); !errors.Is(err, ErrIncidentExists) {
		t.Fatalf("expected ErrIncidentExists, got %v", err)
	}

	settled, err := c.SettleCompensation(ctx, l1.ID)
	if err != nil {
		t.Fatalf("SettleCompensation: %v", err)
	}
	if settled.CompensationStatus != CompSettled {
		t.Fatalf("expected settled, got %s", settled.CompensationStatus)
	}
	if _, err := c.SettleCompensation(ctx, l1.ID); !errors.Is(err, ErrNoPendingComp) {
		t.Fatalf("expected ErrNoPendingComp, got %v", err)
	}

	// Lost book closes the loan immediately.
	l2, _ := c.CreateLoan(ctx, uuid.New(), uuid.New(), 7)
	lost, err := c.RecordIncident(ctx, l2.ID, IncidentLost, "hilang di kampus", nil)
	if err != nil {
		t.Fatalf("RecordIncident lost: %v", err)
	}
	if lost.Status != StatusReturned || lost.FinalCompensation != RecommendedLostIDR || lost.CompensationStatus != CompPending {
		t.Fatalf("unexpected lost loan: %+v", lost)
	}
}

func TestListLoans_FiltersAndEmptySearch(t *testing.T) {
	ctx := context.Background()
	c, _ := newTestConcept(time.Now().UTC())

	u1, u2 := uuid.New(), uuid.New()
	b1, b2 := uuid.New(), uuid.New()
	_, _ = c.CreateLoan(ctx, u1, b1, 7)
	_, _ = c.RequestLoan(ctx, u2, b2)

	if _, err := c.ListLoans(ctx, ListFilter{Status: "bogus"}); !errors.Is(err, ErrInvalidStatus) {
		t.Fatalf("expected ErrInvalidStatus, got %v", err)
	}
	if _, err := c.ListLoans(ctx, ListFilter{CompensationStatus: "bogus"}); !errors.Is(err, ErrInvalidCompFilter) {
		t.Fatalf("expected ErrInvalidCompFilter, got %v", err)
	}

	empty, err := c.ListLoans(ctx, ListFilter{Search: true})
	if err != nil || empty.Total != 0 {
		t.Fatalf("expected empty search result, got %+v err=%v", empty, err)
	}

	byUser, err := c.ListLoans(ctx, ListFilter{UserID: &u1})
	if err != nil || byUser.Total != 1 {
		t.Fatalf("expected 1 loan for u1, got %+v err=%v", byUser, err)
	}

	activeLoan, err := c.GetActiveLoanForBook(ctx, u1, b1)
	if err != nil || activeLoan == nil {
		t.Fatalf("expected active loan for u1/b1, got %v err=%v", activeLoan, err)
	}
}
