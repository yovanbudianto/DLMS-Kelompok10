package identity

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestRegisterAndAuthenticate(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())

	u, err := c.Register(ctx, "  Siti@Example.COM ", "Siti Rahma", "Rahasia123", "")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if u.Email != "siti@example.com" || u.Role != RoleMember || !u.IsActive {
		t.Fatalf("unexpected user: %+v", u)
	}

	authUser, err := c.Authenticate(ctx, "siti@example.com", "Rahasia123")
	if err != nil || authUser.ID != u.ID {
		t.Fatalf("Authenticate failed: %+v err=%v", authUser, err)
	}
	if _, err := c.Authenticate(ctx, "siti@example.com", "Salah123"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
	if _, err := c.Authenticate(ctx, "unknown@example.com", "Rahasia123"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials for unknown email, got %v", err)
	}
}

func TestRegister_ValidationAndDuplicate(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())

	if _, err := c.Register(ctx, "not-an-email", "Budi", "Pass1234", RoleMember); !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("expected ErrInvalidEmail, got %v", err)
	}
	if _, err := c.Register(ctx, "budi@example.com", "B", "Pass1234", RoleMember); !errors.Is(err, ErrInvalidFullName) {
		t.Fatalf("expected ErrInvalidFullName, got %v", err)
	}
	if _, err := c.Register(ctx, "budi@example.com", "Budi", "lemah", RoleMember); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("expected ErrWeakPassword, got %v", err)
	}
	if _, err := c.Register(ctx, "budi@example.com", "Budi", "Pass1234", "superuser"); !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("expected ErrInvalidRole, got %v", err)
	}

	if _, err := c.Register(ctx, "budi@example.com", "Budi Santoso", "Pass1234", RoleMember); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if _, err := c.Register(ctx, "BUDI@example.com", "Budi Lain", "Pass1234", RoleMember); !errors.Is(err, ErrEmailExists) {
		t.Fatalf("expected ErrEmailExists, got %v", err)
	}
}

func TestUpdateProfileAndChangePassword(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())

	u, _ := c.Register(ctx, "ani@example.com", "Ani", "Lama1234", RoleMember)
	updated, err := c.UpdateProfile(ctx, u.ID, "Ani Wijaya")
	if err != nil || updated.FullName != "Ani Wijaya" {
		t.Fatalf("UpdateProfile: %+v err=%v", updated, err)
	}
	if _, err := c.UpdateProfile(ctx, u.ID, "A"); !errors.Is(err, ErrInvalidFullName) {
		t.Fatalf("expected ErrInvalidFullName, got %v", err)
	}

	if err := c.ChangePassword(ctx, u.ID, "Salah123", "Baru1234"); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("expected ErrWrongPassword, got %v", err)
	}
	if err := c.ChangePassword(ctx, u.ID, "Lama1234", "Lama1234"); !errors.Is(err, ErrSamePassword) {
		t.Fatalf("expected ErrSamePassword, got %v", err)
	}
	if err := c.ChangePassword(ctx, u.ID, "Lama1234", "Baru1234"); err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}
	if _, err := c.Authenticate(ctx, "ani@example.com", "Baru1234"); err != nil {
		t.Fatalf("Authenticate with new password failed: %v", err)
	}
}

func TestPasswordReset_FlowAndExpiry(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	c.now = func() time.Time { return now }

	u, _ := c.Register(ctx, "reset@example.com", "Reset User", "OldPass123", RoleMember)

	// Unknown email returns found=false, err=nil.
	_, _, found, err := c.RequestPasswordReset(ctx, "ghost@example.com")
	if err != nil || found {
		t.Fatalf("expected found=false err=nil, got found=%v err=%v", found, err)
	}

	token, _, found, err := c.RequestPasswordReset(ctx, u.Email)
	if err != nil || !found || token == "" {
		t.Fatalf("RequestPasswordReset failed: found=%v err=%v", found, err)
	}

	uid, err := c.ResetPassword(ctx, token, "NewPass456")
	if err != nil || uid != u.ID {
		t.Fatalf("ResetPassword failed: uid=%v err=%v", uid, err)
	}
	// Reusing token must fail.
	if _, err := c.ResetPassword(ctx, token, "Another789"); !errors.Is(err, ErrInvalidResetToken) {
		t.Fatalf("expected ErrInvalidResetToken on reuse, got %v", err)
	}

	// Expired token must fail.
	token2, _, _, _ := c.RequestPasswordReset(ctx, u.Email)
	now = now.Add(31 * time.Minute)
	if _, err := c.ResetPassword(ctx, token2, "LatePass123"); !errors.Is(err, ErrExpiredResetToken) {
		t.Fatalf("expected ErrExpiredResetToken, got %v", err)
	}
}

func TestRoleActiveAndListUsers(t *testing.T) {
	ctx := context.Background()
	c := New(NewMemoryStore())

	admin, _ := c.Register(ctx, "admin@example.com", "Admin Satu", "Admin1234", RoleAdmin)
	member, _ := c.Register(ctx, "member@example.com", "Member Satu", "Member123", RoleMember)

	if _, err := c.UpdateRole(ctx, admin.ID, admin.ID, RoleMember); !errors.Is(err, ErrCannotSelfDemote) {
		t.Fatalf("expected ErrCannotSelfDemote, got %v", err)
	}
	if _, err := c.SetActive(ctx, admin.ID, admin.ID, false); !errors.Is(err, ErrCannotSelfDemote) {
		t.Fatalf("expected ErrCannotSelfDemote on self-deactivate, got %v", err)
	}

	promoted, err := c.UpdateRole(ctx, admin.ID, member.ID, RoleLibrarian)
	if err != nil || promoted.Role != RoleLibrarian {
		t.Fatalf("UpdateRole failed: %+v err=%v", promoted, err)
	}
	if _, err := c.SetActive(ctx, admin.ID, member.ID, false); err != nil {
		t.Fatalf("SetActive false: %v", err)
	}
	if _, err := c.Authenticate(ctx, member.Email, "Member123"); !errors.Is(err, ErrAccountInactive) {
		t.Fatalf("expected ErrAccountInactive, got %v", err)
	}

	res, err := c.ListUsers(ctx, ListFilter{Role: RoleLibrarian, Query: "Member"})
	if err != nil || res.Total != 1 || res.Items[0].ID != member.ID {
		t.Fatalf("unexpected ListUsers: %+v err=%v", res, err)
	}
	if _, err := c.ListUsers(ctx, ListFilter{Role: "bad"}); !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("expected ErrInvalidRole, got %v", err)
	}
	if _, err := c.GetByID(ctx, uuid.Nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for nil ID, got %v", err)
	}
}
