# Diagram Arsitektur Sistem (C2)

**Proyek:** DLMS (Digital Library Management System)  
**Tim:** Kelompok 10, Fakultas Teknik, Universitas Widya Mandala Surabaya  
**Referensi Terkait:** [`docs/part-b.md`](part-b.md) | [`docs/permissions.md`](permissions.md) | [`docs/erd.md`](erd.md) | [`docs/openapi.yaml`](openapi.yaml)

---

## 1. Gambaran Besar Arsitektur Sistem

DLMS menggunakan arsitektur **decoupled client-server** dengan pola **Same-Origin BFF Proxy** di Next.js dan pola **Concepts + Syncs** di backend Go.

```mermaid
flowchart LR
    User["Browser Pengguna\n(Desktop / Mobile)"] -->|HTTPS| Next["Frontend Next.js 16\n(App Router + React 19 + pdf.js)"]

    subgraph Frontend["Lapisan Presentasi (frontend/)"]
        Next --> UI["Halaman & Komponen UI\n(AppShell, Catalog, Reader, Staff Desk)"]
        Next --> Proxy["Next.js Rewrite Proxy\n/api/v1/* & /docs/*"]
    end

    Proxy -->|HTTP/HTTPS ke API_INTERNAL_URL| MW["API Layer (internal/api)\nchi Router + CORS + Rate Limit + Auth/CSRF"]

    subgraph Backend["Backend Go 1.24 (backend/)"]
        MW --> Syncs["Syncs Layer (internal/syncs)\nOrkestrasi Aturan Lintas-Concept"]
        Worker["Background Worker\nExpireStaleHolds (tiap 1 menit)"] --> Syncs
        Syncs --> Concepts["9 Concept Mandiri\n(internal/concepts/*)"]
    end

    Concepts -->|Production / Docker| PG[("PostgreSQL 16\n(pgx/v5 + Goose Migrations)")]
    Concepts -->|Demo / Unit Test| Mem[("In-Memory Store\n(DATABASE_URL=memory)")]
```

---

## 2. Arsitektur Internal Backend (Concepts + Syncs)

Prinsip utama backend DLMS adalah **isolasi domain yang ketat**:

- Lapisan `internal/api` tipis: hanya menangani parsing HTTP, middleware keamanan, dan konversi error ke format JSON.
- Lapisan `internal/syncs` adalah **satu-satunya tempat** yang menggabungkan dua atau lebih concept.
- Sembilan package di `internal/concepts/` **tidak saling mengimpor satu sama lain** dan merujuk entitas lintas-concept hanya melalui UUID (*reference by ID*, tanpa foreign key lintas-concept).
- Setiap concept memiliki interface `Store` dengan dua implementasi: `pg_store.go` (PostgreSQL) dan `memory_store.go` (RAM untuk mode preview dan unit test cepat).

```mermaid
flowchart TD
    API["internal/api\n(server.go, middleware.go, ebook.go, verification.go, reports.go)"] --> SYNCS["internal/syncs\n(Services: BorrowBook, ReturnBook, ReviewVerification, OpenEbook, DeleteBook, ...)"]

    SYNCS --> C1["identity\n(users, password_resets)"]
    SYNCS --> C2["session\n(sessions)"]
    SYNCS --> C3["catalog\n(books, tags, book_tags)"]
    SYNCS --> C4["circulation\n(loans)"]
    SYNCS --> C5["reservation\n(reservations)"]
    SYNCS --> C6["review\n(reviews)"]
    SYNCS --> C7["readinglist\n(reading_lists, items)"]
    SYNCS --> C8["verification\n(identity_verifications)"]
    SYNCS --> C9["ebook\n(ebooks PDF)"]

    C1 & C2 & C3 & C4 & C5 & C6 & C7 & C8 & C9 --> STORE{"Store Interface"}
    STORE -->|pg_store.go| PG[("PostgreSQL 16")]
    STORE -->|memory_store.go| MEM[("In-Memory Map")]
```

---

## 3. Alur Request & Keamanan (Contoh: Pengajuan Pinjam Buku)

```mermaid
sequenceDiagram
    actor M as Anggota (Browser)
    participant N as Next.js Proxy (/api/v1)
    participant MW as Go Middleware (RateLimit, Auth, CSRF)
    participant S as Syncs (BorrowBook)
    participant V as Verification
    participant C as Catalog
    participant L as Circulation

    M->>N: POST /api/v1/loans (Cookie sesi + X-CSRF-Token)
    N->>MW: Forward ke API_INTERNAL_URL/api/v1/loans
    MW->>MW: Cek IP Rate Limit, validasi cookie sesi & CSRF token
    MW->>S: BorrowBook(userID, bookID)
    S->>V: Cek status KTP/KTM == verified
    V-->>S: OK (verified)
    S->>L: Cek kuota aktif < 5 & tidak ada pinjaman ganda
    S->>C: DecrementAvailable(bookID)
    C-->>S: Stok tersedia dikurangi 1
    S->>L: CreatePendingLoan(userID, bookID)
    L-->>S: Loan (status: pending)
    S-->>M: 201 Created (EnrichedLoan JSON)
```

---

## 4. Topologi Deployment

### 4.1 Pengembangan Lokal (Docker Compose)

```mermaid
flowchart LR
    Browser["Browser (localhost:3000)"] --> FE["Container frontend\nNext.js :3000"]
    FE -->|API_INTERNAL_URL=http://api:8080| API["Container api\nGo Binary :8080\n(127.0.0.1:8080)"]
    API --> DB[("Container postgres\nPostgreSQL 16 :5432\n(127.0.0.1:5432)")]
```

### 4.2 Deployment Cloud (Vercel + Backend Container)

```mermaid
flowchart LR
    Browser["Browser Pengguna"] -->|HTTPS| Vercel["Vercel (Frontend Next.js)\nRoot Directory: frontend"]
    Vercel -->|Rewrite /api/v1/* ke API_INTERNAL_URL| API["Cloud Container (Backend Go)\nbackend/Dockerfile · Port 8080\nFRONTEND_ORIGIN, COOKIE_SECURE=true, TRUST_PROXY=true"]
    API --> Store[("Data Store\nPostgreSQL / Memory Mode")]
```

---

## 5. Keputusan Arsitektur Kunci

| Keputusan | Alasan Teknis |
|---|---|
| **Proxy `/api/v1/*` melalui Next.js (`next.config.ts`)** | Membuat browser selalu berkomunikasi dalam **satu origin** (*same-origin*), sehingga cookie sesi `HttpOnly` dan proteksi CSRF bekerja mulus tanpa masalah pemblokiran *third-party cookie* lintas domain. |
| **Concepts + Syncs dengan *Reference by ID*** | Menghindari *circular dependency* antar-domain dan memastikan aturan bisnis kompleks (seperti pembersihan saat `DeleteBook` atau promosi antrean saat `ReturnBook`) tercatat eksplisit di satu tempat (`internal/syncs`). |
| **Dual Store (`PGStore` + `MemoryStore`)** | Memungkinkan seluruh unit test sinkronisasi (`go test ./...`) berjalan dalam hitungan milidetik tanpa setup database, sekaligus mendukung mode preview instan (`DATABASE_URL=memory`). |
| **Migrasi SQL Tertanam (*Embedded Goose*)** | File migrasi `00001` sampai `00008` di-embed langsung ke binary Go (`migrations/embed.go`) dan dijalankan otomatis saat server start, sehingga skema database selalu sinkron di setiap lingkungan. |
| **Background Worker `ExpireStaleHolds`** | Goroutine periodik (setiap 1 menit) di `cmd/api/main.go` melepaskan reservasi `ready` yang melewati batas klaim 48 jam secara otomatis tanpa menunggu ada pengguna yang membuka halaman reservasi. |
