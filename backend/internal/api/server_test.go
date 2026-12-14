package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/dlms-project/dlms/backend/internal/concepts/catalog"
	"github.com/dlms-project/dlms/backend/internal/concepts/circulation"
	"github.com/dlms-project/dlms/backend/internal/concepts/ebook"
	"github.com/dlms-project/dlms/backend/internal/concepts/identity"
	"github.com/dlms-project/dlms/backend/internal/concepts/readinglist"
	"github.com/dlms-project/dlms/backend/internal/concepts/reservation"
	"github.com/dlms-project/dlms/backend/internal/concepts/review"
	"github.com/dlms-project/dlms/backend/internal/concepts/session"
	"github.com/dlms-project/dlms/backend/internal/concepts/verification"
	"github.com/dlms-project/dlms/backend/internal/integrations"
	"github.com/dlms-project/dlms/backend/internal/syncs"
)

type testEnv struct {
	srv *Server
	svc *syncs.Services
}

type authSession struct {
	cookies []*http.Cookie
	csrf    string
	userID  uuid.UUID
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	ttl := 24 * time.Hour
	svc := &syncs.Services{
		Identity:     identity.New(identity.NewMemoryStore()),
		Session:      session.New(session.NewMemoryStore(), ttl),
		Catalog:      catalog.New(catalog.NewMemoryStore()),
		Circulation:  circulation.New(circulation.NewMemoryStore()),
		Reservation:  reservation.New(reservation.NewMemoryStore()),
		Review:       review.New(review.NewMemoryStore()),
		ReadingList:  readinglist.New(readinglist.NewMemoryStore()),
		Verification: verification.New(verification.NewMemoryStore()),
		Ebook:        ebook.New(ebook.NewMemoryStore()),
		Notifier:     integrations.NewLogNotifier(logger),
	}
	srv := NewServer(svc, Config{
		FrontendOrigin:  "http://localhost:3000",
		CookieSecure:    false,
		TrustProxy:      true,
		SessionTTL:      ttl,
		RateLimitPerMin: 500,
		AuthRatePerMin:  100,
		OpenAPISpecPath: "../../../docs/openapi.yaml",
		HealthCheck:     func() error { return nil },
	})
	return &testEnv{srv: srv, svc: svc}
}

func (e *testEnv) doJSON(t *testing.T, method, path string, body any, auth *authSession) *httptest.ResponseRecorder {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rdr = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rdr)
	req.RemoteAddr = "127.0.0.1:12345"
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth != nil {
		for _, c := range auth.cookies {
			req.AddCookie(c)
		}
		if auth.csrf != "" {
			req.Header.Set(CSRFHeaderName, auth.csrf)
		}
	}
	rec := httptest.NewRecorder()
	e.srv.ServeHTTP(rec, req)
	return rec
}

func (e *testEnv) createStaffAndLogin(t *testing.T, email, name, pass string, role identity.Role) *authSession {
	t.Helper()
	ctx := context.Background()
	u, err := e.svc.Identity.Register(ctx, email, name, pass, role)
	if err != nil {
		t.Fatalf("register staff %s: %v", email, err)
	}
	rec := e.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": email, "password": pass,
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s failed: %d %s", email, rec.Code, rec.Body.String())
	}
	var out syncs.AuthResult
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return &authSession{cookies: rec.Result().Cookies(), csrf: out.CSRFToken, userID: u.ID}
}

func testCardBase64(t *testing.T) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 360, 220))
	for y := 0; y < 220; y++ {
		for x := 0; x < 360; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8((x*5 + y*9) % 256), G: uint8((x + y*3) % 256), B: uint8((x ^ y) % 256), A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func testSamplePDF() []byte {
	return []byte("%PDF-1.4\n" + strings.Repeat("0123456789", 120) + "\n%%EOF\n")
}

func TestSystemEndpoints_HealthDocsCORSAndRateLimit(t *testing.T) {
	env := newTestEnv(t)

	// Healthz OK
	rec := env.doJSON(t, http.MethodGet, "/healthz", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("healthz got %d", rec.Code)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing security header")
	}

	// Healthz unhealthy
	env.srv.cfg.HealthCheck = func() error { return errors.New("db down") }
	rec = env.doJSON(t, http.MethodGet, "/healthz", nil, nil)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 for unhealthy, got %d", rec.Code)
	}
	env.srv.cfg.HealthCheck = func() error { return nil }

	// Docs UI & OpenAPI spec
	rec = env.doJSON(t, http.MethodGet, "/docs", nil, nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("docs UI failed: %d", rec.Code)
	}
	rec = env.doJSON(t, http.MethodGet, "/docs/openapi.yaml", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("openapi spec failed: %d", rec.Code)
	}
	env.srv.cfg.OpenAPISpecPath = "nonexistent.yaml"
	rec = env.doJSON(t, http.MethodGet, "/docs/openapi.yaml", nil, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing spec, got %d", rec.Code)
	}

	// CORS preflight
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/books", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	rec = httptest.NewRecorder()
	env.srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Fatalf("CORS preflight failed: %d %v", rec.Code, rec.Header())
	}

	// Rate limiter
	rl := newIPRateLimiter(1, time.Minute, true)
	if !rl.allow("10.0.0.1") || rl.allow("10.0.0.1") {
		t.Fatalf("rate limiter should allow 1 then block")
	}
}

func TestAuthAndVerificationFlow(t *testing.T) {
	env := newTestEnv(t)
	staff := env.createStaffAndLogin(t, "staff@dlms.local", "Petugas Satu", "Staff1234", identity.RoleLibrarian)
	cardB64 := testCardBase64(t)

	// Register member with KTP
	regRec := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email":           "siti@dlms.local",
		"full_name":       "Siti Anggota",
		"password":        "Member1234",
		"document_type":   "ktp",
		"document_number": "3578011505990001",
		"document_image":  cardB64,
	}, nil)
	if regRec.Code != http.StatusCreated {
		t.Fatalf("register failed: %d %s", regRec.Code, regRec.Body.String())
	}
	var regOut syncs.AuthResult
	_ = json.Unmarshal(regRec.Body.Bytes(), &regOut)
	member := &authSession{cookies: regRec.Result().Cookies(), csrf: regOut.CSRFToken, userID: regOut.User.ID}

	// Unauthenticated request -> 401
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/auth/me", nil, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	// Missing CSRF on mutating request -> 403
	noCSRF := &authSession{cookies: member.cookies}
	if rec := env.doJSON(t, http.MethodPatch, "/api/v1/auth/me", map[string]string{"full_name": "Baru"}, noCSRF); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for missing CSRF, got %d", rec.Code)
	}

	// GetMe & UpdateMe
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/auth/me", nil, member); rec.Code != http.StatusOK {
		t.Fatalf("GetMe failed: %d", rec.Code)
	}
	if rec := env.doJSON(t, http.MethodPatch, "/api/v1/auth/me", map[string]string{"full_name": "Siti Rahmawati"}, member); rec.Code != http.StatusOK {
		t.Fatalf("UpdateMe failed: %d %s", rec.Code, rec.Body.String())
	}

	// Member cannot access staff verifications -> 403
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/verifications", nil, member); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for member on /verifications, got %d", rec.Code)
	}

	// Staff lists, downloads image, rejects, member resubmits, staff approves
	listRec := env.doJSON(t, http.MethodGet, "/api/v1/verifications?status=pending", nil, staff)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list verifications: %d", listRec.Code)
	}
	var vList struct {
		Items []struct {
			ID uuid.UUID `json:"id"`
		} `json:"items"`
	}
	_ = json.Unmarshal(listRec.Body.Bytes(), &vList)
	if len(vList.Items) != 1 {
		t.Fatalf("expected 1 pending verification, got %d", len(vList.Items))
	}
	verID := vList.Items[0].ID

	docRec := env.doJSON(t, http.MethodGet, "/api/v1/verifications/"+verID.String()+"/document", nil, staff)
	if docRec.Code != http.StatusOK || docRec.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("verification document failed: %d %s", docRec.Code, docRec.Header().Get("Content-Type"))
	}

	rejRec := env.doJSON(t, http.MethodPost, "/api/v1/verifications/"+verID.String()+"/reject", map[string]string{"reason": "Foto kurang jelas"}, staff)
	if rejRec.Code != http.StatusOK {
		t.Fatalf("reject verification failed: %d %s", rejRec.Code, rejRec.Body.String())
	}

	if rec := env.doJSON(t, http.MethodGet, "/api/v1/verification/me", nil, member); rec.Code != http.StatusOK {
		t.Fatalf("get my verification failed: %d", rec.Code)
	}

	resubRec := env.doJSON(t, http.MethodPost, "/api/v1/verification/me", map[string]any{
		"document_type":   "ktp",
		"document_number": "3578011505990001",
		"document_image":  cardB64,
	}, member)
	if resubRec.Code != http.StatusCreated {
		t.Fatalf("resubmit failed: %d %s", resubRec.Code, resubRec.Body.String())
	}

	appRec := env.doJSON(t, http.MethodPost, "/api/v1/verifications/"+verID.String()+"/approve", nil, staff)
	if appRec.Code != http.StatusOK {
		t.Fatalf("approve verification failed: %d %s", appRec.Code, appRec.Body.String())
	}

	// Change password -> issues fresh cookies
	cpRec := env.doJSON(t, http.MethodPost, "/api/v1/auth/password", map[string]string{
		"current_password": "Member1234",
		"new_password":     "Member5678",
	}, member)
	if cpRec.Code != http.StatusOK {
		t.Fatalf("change password failed: %d %s", cpRec.Code, cpRec.Body.String())
	}
	var cpOut syncs.AuthResult
	_ = json.Unmarshal(cpRec.Body.Bytes(), &cpOut)
	member = &authSession{cookies: cpRec.Result().Cookies(), csrf: cpOut.CSRFToken, userID: member.userID}

	// Forgot & reset password
	fpRec := env.doJSON(t, http.MethodPost, "/api/v1/auth/forgot-password", map[string]string{"email": "siti@dlms.local"}, nil)
	if fpRec.Code != http.StatusOK {
		t.Fatalf("forgot password failed: %d", fpRec.Code)
	}
	var fpOut map[string]any
	_ = json.Unmarshal(fpRec.Body.Bytes(), &fpOut)
	resetTok, _ := fpOut["dev_reset_token"].(string)
	if resetTok == "" {
		t.Fatalf("expected dev_reset_token in non-secure mode")
	}
	rpRec := env.doJSON(t, http.MethodPost, "/api/v1/auth/reset-password", map[string]string{
		"token":        resetTok,
		"new_password": "Member9999",
	}, nil)
	if rpRec.Code != http.StatusOK {
		t.Fatalf("reset password failed: %d %s", rpRec.Code, rpRec.Body.String())
	}

	// Re-login and logout
	loginRec := env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": "siti@dlms.local", "password": "Member9999",
	}, nil)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login after reset failed: %d", loginRec.Code)
	}
	var loginOut syncs.AuthResult
	_ = json.Unmarshal(loginRec.Body.Bytes(), &loginOut)
	member = &authSession{cookies: loginRec.Result().Cookies(), csrf: loginOut.CSRFToken, userID: member.userID}

	if rec := env.doJSON(t, http.MethodPost, "/api/v1/auth/logout", nil, member); rec.Code != http.StatusNoContent {
		t.Fatalf("logout failed: %d", rec.Code)
	}
}

func TestCatalogEbookCirculationReservationReviewReadingListAndAdmin(t *testing.T) {
	env := newTestEnv(t)
	admin := env.createStaffAndLogin(t, "admin@dlms.local", "Admin Utama", "Admin1234", identity.RoleAdmin)
	librarian := env.createStaffAndLogin(t, "lib@dlms.local", "Petugas Meja", "Staff1234", identity.RoleLibrarian)
	cardB64 := testCardBase64(t)

	registerVerified := func(email, name, nik string) *authSession {
		reg := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
			"email": email, "full_name": name, "password": "Member1234",
			"document_type": "ktp", "document_number": nik, "document_image": cardB64,
		}, nil)
		if reg.Code != http.StatusCreated {
			t.Fatalf("register %s: %d %s", email, reg.Code, reg.Body.String())
		}
		var out syncs.AuthResult
		_ = json.Unmarshal(reg.Body.Bytes(), &out)
		v, err := env.svc.Verification.GetByUser(context.Background(), out.User.ID)
		if err != nil {
			t.Fatalf("GetByUser verification: %v", err)
		}
		if _, err := env.svc.Verification.Approve(context.Background(), v.ID, librarian.userID); err != nil {
			t.Fatalf("Approve verification: %v", err)
		}
		return &authSession{cookies: reg.Result().Cookies(), csrf: out.CSRFToken, userID: out.User.ID}
	}

	m1 := registerVerified("m1@dlms.local", "Anggota Satu", "3578011505990001")
	m2 := registerVerified("m2@dlms.local", "Anggota Dua", "3578011505990002")

	// Tags & Book CRUD
	tagRec := env.doJSON(t, http.MethodPost, "/api/v1/tags", map[string]string{"name": "Teknologi"}, librarian)
	if tagRec.Code != http.StatusCreated {
		t.Fatalf("create tag: %d %s", tagRec.Code, tagRec.Body.String())
	}
	var tag catalog.Tag
	_ = json.Unmarshal(tagRec.Body.Bytes(), &tag)
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/tags", nil, nil); rec.Code != http.StatusOK {
		t.Fatalf("list tags: %d", rec.Code)
	}

	bookRec := env.doJSON(t, http.MethodPost, "/api/v1/books", map[string]any{
		"isbn": "978-602-0000-01", "title": "Sistem Terdistribusi", "author": "Tanenbaum",
		"publisher": "Pearson", "published_year": 2020, "total_copies": 1, "tag_ids": []uuid.UUID{tag.ID},
	}, librarian)
	if bookRec.Code != http.StatusCreated {
		t.Fatalf("create book: %d %s", bookRec.Code, bookRec.Body.String())
	}
	var book catalog.Book
	_ = json.Unmarshal(bookRec.Body.Bytes(), &book)

	if rec := env.doJSON(t, http.MethodGet, "/api/v1/books?page=1&limit=10&available=true", nil, m1); rec.Code != http.StatusOK {
		t.Fatalf("list books: %d", rec.Code)
	}
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/books/"+book.ID.String(), nil, m1); rec.Code != http.StatusOK {
		t.Fatalf("get book detail: %d", rec.Code)
	}
	if rec := env.doJSON(t, http.MethodPatch, "/api/v1/books/"+book.ID.String(), map[string]any{"description": "Edisi terbaru"}, librarian); rec.Code != http.StatusOK {
		t.Fatalf("update book: %d", rec.Code)
	}
	if rec := env.doJSON(t, http.MethodPut, "/api/v1/books/"+book.ID.String()+"/tags", map[string]any{"tag_ids": []uuid.UUID{tag.ID}}, librarian); rec.Code != http.StatusOK {
		t.Fatalf("set book tags: %d", rec.Code)
	}

	// E-book upload, read, delete
	putReq := httptest.NewRequest(http.MethodPut, "/api/v1/books/"+book.ID.String()+"/ebook", bytes.NewReader(testSamplePDF()))
	putReq.Header.Set("Content-Type", "application/pdf")
	putReq.Header.Set("X-File-Name", "materi.pdf")
	putReq.Header.Set(CSRFHeaderName, librarian.csrf)
	for _, c := range librarian.cookies {
		putReq.AddCookie(c)
	}
	putRec := httptest.NewRecorder()
	env.srv.ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusOK {
		t.Fatalf("upload ebook: %d %s", putRec.Code, putRec.Body.String())
	}
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/books/"+book.ID.String()+"/ebook", nil, m1); rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("read ebook: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if rec := env.doJSON(t, http.MethodDelete, "/api/v1/books/"+book.ID.String()+"/ebook", nil, librarian); rec.Code != http.StatusNoContent {
		t.Fatalf("delete ebook: %d", rec.Code)
	}

	// Circulation: m1 borrows -> handover -> renew -> incident -> settle -> m2 reserves -> m1 returns -> m2 claims -> reject another
	borrowRec := env.doJSON(t, http.MethodPost, "/api/v1/loans", map[string]any{"book_id": book.ID}, m1)
	if borrowRec.Code != http.StatusCreated {
		t.Fatalf("borrow book: %d %s", borrowRec.Code, borrowRec.Body.String())
	}
	var loan circulation.Loan
	_ = json.Unmarshal(borrowRec.Body.Bytes(), &loan)

	if rec := env.doJSON(t, http.MethodGet, "/api/v1/loans?scope=all", nil, librarian); rec.Code != http.StatusOK {
		t.Fatalf("list loans: %d", rec.Code)
	}
	if rec := env.doJSON(t, http.MethodPost, "/api/v1/loans/"+loan.ID.String()+"/handover", nil, librarian); rec.Code != http.StatusOK {
		t.Fatalf("handover: %d %s", rec.Code, rec.Body.String())
	}
	if rec := env.doJSON(t, http.MethodPost, "/api/v1/loans/"+loan.ID.String()+"/renew", nil, m1); rec.Code != http.StatusOK {
		t.Fatalf("renew: %d %s", rec.Code, rec.Body.String())
	}
	if rec := env.doJSON(t, http.MethodPost, "/api/v1/loans/"+loan.ID.String()+"/incident", map[string]any{
		"incident_type": "damaged", "incident_note": "halaman terlipat",
	}, librarian); rec.Code != http.StatusOK {
		t.Fatalf("record incident: %d %s", rec.Code, rec.Body.String())
	}
	if rec := env.doJSON(t, http.MethodPatch, "/api/v1/loans/"+loan.ID.String()+"/compensation", nil, librarian); rec.Code != http.StatusOK {
		t.Fatalf("settle compensation: %d %s", rec.Code, rec.Body.String())
	}

	// m2 reserves while 0 copies available
	resRec := env.doJSON(t, http.MethodPost, "/api/v1/reservations", map[string]any{"book_id": book.ID}, m2)
	if resRec.Code != http.StatusCreated {
		t.Fatalf("place reservation: %d %s", resRec.Code, resRec.Body.String())
	}
	var hold reservation.Reservation
	_ = json.Unmarshal(resRec.Body.Bytes(), &hold)
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/reservations?scope=all", nil, librarian); rec.Code != http.StatusOK {
		t.Fatalf("list reservations: %d", rec.Code)
	}

	// m1 returns -> promotes m2's reservation
	if rec := env.doJSON(t, http.MethodPost, "/api/v1/loans/"+loan.ID.String()+"/return", nil, librarian); rec.Code != http.StatusOK {
		t.Fatalf("return book: %d %s", rec.Code, rec.Body.String())
	}

	// m2 claims reservation -> creates pending loan -> librarian rejects it so copy returns to shelf
	claimRec := env.doJSON(t, http.MethodPost, "/api/v1/reservations/"+hold.ID.String()+"/claim", nil, m2)
	if claimRec.Code != http.StatusCreated {
		t.Fatalf("claim reservation: %d %s", claimRec.Code, claimRec.Body.String())
	}
	var loan2 circulation.Loan
	_ = json.Unmarshal(claimRec.Body.Bytes(), &loan2)
	if rec := env.doJSON(t, http.MethodPost, "/api/v1/loans/"+loan2.ID.String()+"/reject", nil, librarian); rec.Code != http.StatusOK {
		t.Fatalf("reject loan: %d %s", rec.Code, rec.Body.String())
	}

	// Reviews (m1 borrowed book, so m1 can review)
	revRec := env.doJSON(t, http.MethodPost, "/api/v1/books/"+book.ID.String()+"/reviews", map[string]any{
		"rating": 5, "comment": "Sangat membantu kuliah",
	}, m1)
	if revRec.Code != http.StatusCreated {
		t.Fatalf("submit review: %d %s", revRec.Code, revRec.Body.String())
	}
	var rev review.Review
	_ = json.Unmarshal(revRec.Body.Bytes(), &rev)
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/books/"+book.ID.String()+"/reviews", nil, m1); rec.Code != http.StatusOK {
		t.Fatalf("list reviews: %d", rec.Code)
	}
	if rec := env.doJSON(t, http.MethodDelete, "/api/v1/reviews/"+rev.ID.String(), nil, m1); rec.Code != http.StatusNoContent {
		t.Fatalf("delete review: %d", rec.Code)
	}

	// Reading Lists
	rlRec := env.doJSON(t, http.MethodPost, "/api/v1/lists", map[string]any{
		"title": "Daftar Wajib", "description": "Semester 5", "is_public": false,
	}, m1)
	if rlRec.Code != http.StatusCreated {
		t.Fatalf("create reading list: %d %s", rlRec.Code, rlRec.Body.String())
	}
	var rl readinglist.ReadingList
	_ = json.Unmarshal(rlRec.Body.Bytes(), &rl)
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/lists", nil, m1); rec.Code != http.StatusOK {
		t.Fatalf("list reading lists: %d", rec.Code)
	}
	if rec := env.doJSON(t, http.MethodPost, "/api/v1/lists/"+rl.ID.String()+"/items", map[string]any{
		"book_id": book.ID, "note": "Bab 1-3",
	}, m1); rec.Code != http.StatusCreated {
		t.Fatalf("add reading list item: %d %s", rec.Code, rec.Body.String())
	}
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/lists/"+rl.ID.String(), nil, m1); rec.Code != http.StatusOK {
		t.Fatalf("get reading list detail: %d", rec.Code)
	}
	if rec := env.doJSON(t, http.MethodPatch, "/api/v1/lists/"+rl.ID.String(), map[string]any{"title": "Daftar Revisi"}, m1); rec.Code != http.StatusOK {
		t.Fatalf("update reading list: %d", rec.Code)
	}
	if rec := env.doJSON(t, http.MethodDelete, "/api/v1/lists/"+rl.ID.String()+"/items/"+book.ID.String(), nil, m1); rec.Code != http.StatusNoContent {
		t.Fatalf("remove reading list item: %d", rec.Code)
	}
	if rec := env.doJSON(t, http.MethodDelete, "/api/v1/lists/"+rl.ID.String(), nil, m1); rec.Code != http.StatusNoContent {
		t.Fatalf("delete reading list: %d", rec.Code)
	}

	// Dashboard, Staff Overview, Admin users & reports
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/dashboard", nil, m1); rec.Code != http.StatusOK {
		t.Fatalf("dashboard: %d", rec.Code)
	}
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/staff/overview", nil, librarian); rec.Code != http.StatusOK {
		t.Fatalf("staff overview: %d", rec.Code)
	}
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/users?page=1&limit=10", nil, admin); rec.Code != http.StatusOK {
		t.Fatalf("list users: %d", rec.Code)
	}
	if rec := env.doJSON(t, http.MethodPatch, "/api/v1/users/"+m2.userID.String()+"/role", map[string]string{"role": "librarian"}, admin); rec.Code != http.StatusOK {
		t.Fatalf("update user role: %d %s", rec.Code, rec.Body.String())
	}
	if rec := env.doJSON(t, http.MethodPatch, "/api/v1/users/"+m2.userID.String()+"/status", map[string]bool{"is_active": false}, admin); rec.Code != http.StatusOK {
		t.Fatalf("update user status: %d %s", rec.Code, rec.Body.String())
	}
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/reports/summary", nil, admin); rec.Code != http.StatusOK {
		t.Fatalf("report summary: %d %s", rec.Code, rec.Body.String())
	}
	csvRec := env.doJSON(t, http.MethodGet, "/api/v1/reports/loans.csv", nil, admin)
	if csvRec.Code != http.StatusOK || !strings.Contains(csvRec.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("report csv: %d %s", csvRec.Code, csvRec.Header().Get("Content-Type"))
	}

	// Delete book once all copies are back on shelf
	if rec := env.doJSON(t, http.MethodDelete, "/api/v1/books/"+book.ID.String(), nil, librarian); rec.Code != http.StatusNoContent {
		t.Fatalf("delete book: %d %s", rec.Code, rec.Body.String())
	}
}

func TestValidationAndBadInputErrors(t *testing.T) {
	env := newTestEnv(t)
	admin := env.createStaffAndLogin(t, "erradmin@dlms.local", "Admin Err", "Admin1234", identity.RoleAdmin)

	// Invalid UUID params
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/books/not-a-uuid", nil, nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad book UUID, got %d", rec.Code)
	}
	if rec := env.doJSON(t, http.MethodDelete, "/api/v1/books/not-a-uuid", nil, admin); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad delete UUID, got %d", rec.Code)
	}

	// Invalid query bounds
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/books?limit=999", nil, nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for limit=999, got %d", rec.Code)
	}
	if rec := env.doJSON(t, http.MethodGet, "/api/v1/users?page=-1", nil, admin); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for page=-1, got %d", rec.Code)
	}

	// Malformed JSON and empty body
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader("{bad"))
	rec := httptest.NewRecorder()
	env.srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for malformed JSON, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(""))
	rec = httptest.NewRecorder()
	env.srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty body, got %d", rec.Code)
	}
}
