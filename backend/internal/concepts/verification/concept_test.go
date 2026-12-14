package verification

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/google/uuid"
)

func sampleCardPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8((x*7 + y*13) % 256),
				G: uint8((x*3 + y*5) % 256),
				B: uint8((x ^ y) % 256),
				A: 255,
			})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestValidNIK_AndMasking(t *testing.T) {
	if !ValidNIK("3578011505990001") {
		t.Fatalf("expected valid male NIK")
	}
	if !ValidNIK("3578015505990001") {
		t.Fatalf("expected valid female NIK (day+40)")
	}
	for _, bad := range []string{"12345", "0178011505990001", "3578019905990001", "3578011513990001", "3578011505990000", "357801150599000A"} {
		if ValidNIK(bad) {
			t.Fatalf("expected %q to be invalid NIK", bad)
		}
	}
	v := Verification{DocNumber: "3578011505990001"}.Masked()
	if v.DocNumber != "3578••••••••••01" {
		t.Fatalf("unexpected masked doc number: %q", v.DocNumber)
	}
}

func TestValidate_ErrorsAndNormalization(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())
	img := sampleCardPNG(t, 400, 240)

	if _, err := c.Validate(ctx, uuid.New(), Submission{DocType: "sim", DocNumber: "12345", Image: img}); !errors.Is(err, ErrInvalidDocType) {
		t.Fatalf("expected ErrInvalidDocType, got %v", err)
	}
	if _, err := c.Validate(ctx, uuid.New(), Submission{DocType: DocKTP, DocNumber: "123", Image: img}); !errors.Is(err, ErrInvalidNIK) {
		t.Fatalf("expected ErrInvalidNIK, got %v", err)
	}
	if _, err := c.Validate(ctx, uuid.New(), Submission{DocType: DocKTM, DocNumber: "12", Institution: "UWMS", Image: img}); !errors.Is(err, ErrInvalidNIM) {
		t.Fatalf("expected ErrInvalidNIM, got %v", err)
	}
	if _, err := c.Validate(ctx, uuid.New(), Submission{DocType: DocKTM, DocNumber: "5803025003", Institution: "AB", Image: img}); !errors.Is(err, ErrInvalidInstitution) {
		t.Fatalf("expected ErrInvalidInstitution, got %v", err)
	}
	if _, err := c.Validate(ctx, uuid.New(), Submission{DocType: DocKTP, DocNumber: "3578011505990001", Image: []byte("not-an-image")}); !errors.Is(err, ErrInvalidImage) {
		t.Fatalf("expected ErrInvalidImage, got %v", err)
	}
	// Too small dimensions.
	smallImg := sampleCardPNG(t, 100, 80)
	if _, err := c.Validate(ctx, uuid.New(), Submission{DocType: DocKTP, DocNumber: "3578011505990001", Image: smallImg}); !errors.Is(err, ErrInvalidImage) {
		t.Fatalf("expected ErrInvalidImage for small image, got %v", err)
	}
}

func TestSubmitApproveAndDuplicateDocument(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())
	img := sampleCardPNG(t, 400, 240)
	u1, u2, staff := uuid.New(), uuid.New(), uuid.New()

	sub := Submission{DocType: DocKTP, DocNumber: "3578-0115-0599-0001", Image: img}
	v, err := c.Submit(ctx, u1, sub)
	if err != nil || v.Status != StatusPending || v.DocNumber != "3578011505990001" {
		t.Fatalf("Submit: %+v err=%v", v, err)
	}
	if _, err := c.Submit(ctx, u1, sub); !errors.Is(err, ErrAlreadySubmitted) {
		t.Fatalf("expected ErrAlreadySubmitted, got %v", err)
	}
	if _, err := c.Submit(ctx, u2, sub); !errors.Is(err, ErrDocumentInUse) {
		t.Fatalf("expected ErrDocumentInUse, got %v", err)
	}

	verified, err := c.IsVerified(ctx, u1)
	if err != nil || verified {
		t.Fatalf("pending user must not be verified")
	}

	approved, err := c.Approve(ctx, v.ID, staff)
	if err != nil || approved.Status != StatusVerified {
		t.Fatalf("Approve: %+v err=%v", approved, err)
	}
	verified, err = c.IsVerified(ctx, u1)
	if err != nil || !verified {
		t.Fatalf("approved user must be verified")
	}
	if _, err := c.Approve(ctx, v.ID, staff); !errors.Is(err, ErrNotPending) {
		t.Fatalf("expected ErrNotPending on re-approve, got %v", err)
	}
}

func TestRejectAndResubmit(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())
	img := sampleCardPNG(t, 400, 240)
	userID, staff := uuid.New(), uuid.New()

	v, err := c.Submit(ctx, userID, Submission{
		DocType: DocKTM, DocNumber: "5803025003", Institution: "Universitas Widya Mandala", Image: img,
	})
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if _, err := c.Reject(ctx, v.ID, staff, "no"); !errors.Is(err, ErrInvalidReason) {
		t.Fatalf("expected ErrInvalidReason, got %v", err)
	}
	rej, err := c.Reject(ctx, v.ID, staff, "Foto buram, mohon unggah ulang")
	if err != nil || rej.Status != StatusRejected || rej.RejectReason == "" {
		t.Fatalf("Reject: %+v err=%v", rej, err)
	}

	// Resubmit after rejection keeps the same record ID and resets to pending.
	resub, err := c.Submit(ctx, userID, Submission{
		DocType: DocKTM, DocNumber: "5803025003", Institution: "Universitas Widya Mandala", Image: img,
	})
	if err != nil || resub.Status != StatusPending || resub.ID != v.ID {
		t.Fatalf("Resubmit: %+v err=%v", resub, err)
	}
}

func TestListAndCountPending(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())
	img := sampleCardPNG(t, 400, 240)

	if _, err := c.List(ctx, ListFilter{Status: "unknown"}); !errors.Is(err, ErrInvalidStatus) {
		t.Fatalf("expected ErrInvalidStatus, got %v", err)
	}

	_, _ = c.Submit(ctx, uuid.New(), Submission{DocType: DocKTP, DocNumber: "3578011505990001", Image: img})
	v2, _ := c.Submit(ctx, uuid.New(), Submission{DocType: DocKTP, DocNumber: "3578011505990002", Image: img})
	_, _ = c.Approve(ctx, v2.ID, uuid.New())

	pendingCount, err := c.CountPending(ctx)
	if err != nil || pendingCount != 1 {
		t.Fatalf("expected 1 pending, got %d err=%v", pendingCount, err)
	}
	list, err := c.List(ctx, ListFilter{Status: StatusVerified})
	if err != nil || list.Total != 1 || list.Items[0].ID != v2.ID {
		t.Fatalf("unexpected List verified: %+v err=%v", list, err)
	}
}
