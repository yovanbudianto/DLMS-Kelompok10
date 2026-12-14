# DLMS — Digital Library Management System

DLMS adalah aplikasi web perpustakaan untuk koleksi buku fisik. **Anggota** mencari buku di katalog, mengajukan pinjaman 7 hari, ikut antrean reservasi saat semua salinan sedang dipinjam, menulis ulasan, dan menyusun daftar bacaan. **Petugas** mengonfirmasi serah terima fisik, menerima pengembalian, menghitung denda keterlambatan (Rp3.000/hari), dan mencatat buku rusak atau hilang. **Admin** mengelola akun dan peran pengguna serta membuat laporan sirkulasi (CSV dan PDF).

## Live URL

| Bagian | URL |
|---|---|
| Frontend | `https://dlms-kampus.vercel.app/` |
| API (via proxy) | `https://dlms-kampus.vercel.app/api/v1/books` |
| Dokumentasi API | `https://dlms-kampus.vercel.app/docs` |
| Health check | `https://dlms-kampus.vercel.app/healthz` |

## Anggota Tim

**Kelompok 10, Fakultas Teknik, Universitas Widya Mandala Surabaya**

| Nama | NIM | Peran tim | Concept yang dimiliki |
|---|---|---|---|
| Fino Teguh Y | 5803025003 | ` Project lead` | ` Catalog` |
| Bendictus Rendra A.P.P | 5803025019 |  `Backend lead` | ` Reservation` |
| Yovan Budianto T | 5803025020 | `Design lead` | ` Verification` |
| Zagar Nasrullah | 5803025048 |  `Frontend lead` | `Circulation` |

Peran tim yang tersedia: Project lead, Design lead, Backend lead, Frontend lead (backend dan frontend lead sekaligus memegang QA & DevOps). Setiap anggota memiliki minimal satu concept: Catalog, Ebook, Circulation, Reservation, Review, ReadingList, Verification, atau Identity & Session.

Concept dalam aplikasi ini: **Catalog, Ebook, Circulation, Reservation, Review, ReadingList, Verification** (verifikasi KTP/KTM) dan **Identity & Session** (autentikasi).

## Struktur Repository

```
/backend    Go REST API
  cmd/api                entry point server HTTP & background worker ExpireStaleHolds
  cmd/seed               pengisi data demo
  internal/concepts/     satu package per concept: catalog, circulation, reservation,
                         review, readinglist, identity, session, verification, ebook (tidak saling import)
  internal/syncs/        satu-satunya tempat concept digabungkan (sinkronisasi) + unit test
  internal/api/          handler HTTP yang tipis, middleware (auth, CSRF, role, rate limit), validasi input
  internal/db/           koneksi PostgreSQL (pgx/v5) dan migrasi otomatis
  internal/integrations/ notifikasi log (LogNotifier)
  migrations/            migrasi goose tertanam (00001–00008)
/frontend   Next.js App Router + TypeScript (lapisan tampilan & proxy /api/v1)
  src/app/               halaman publik, anggota, petugas, dan admin
  src/components/        komponen UI (AppShell floating navbar, BookCard, BookCover, FolioOrnaments, EbookPanel)
  src/lib/               klien API, auth/theme/i18n context, skema validasi Zod
  public/covers/         aset sampul buku lokal & pdf.worker.min.mjs
/docs       dokumen desain dan teknis
  erd.md, erd/           diagram ERD per concept & data dictionary
  openapi.yaml           kontrak API OpenAPI 3
  part-a.md              Part A: Problem and Values (VSD)
  part-b.md, wireframes/ Part B: Functional Design & 8 ekspor wireframe lo-fi Figma
  permissions.md         tabel hak akses lengkap (C3)
  architecture.md        diagram arsitektur sistem & deployment (C2)
  weekly.md              log mingguan tim
DESIGN.md                arah desain visual (Sunlit Folio / Midnight Studio)
Dockerfile               image Docker backend untuk deployment cloud
docker-compose.yml       menjalankan PostgreSQL, API, dan frontend sekaligus secara lokal
```

## Menjalankan Secara Lokal

Kebutuhan: **Go 1.24+**, **Node.js 20+**, dan **Docker Desktop** (untuk PostgreSQL).

### 1. Database

```bash
docker compose up -d postgres
```

### 2. Backend (terminal 1)

```bash
cd backend
# PowerShell: $env:DATABASE_URL="postgres://dlms:dlms_dev_password@localhost:5432/dlms?sslmode=disable"
export DATABASE_URL="postgres://dlms:dlms_dev_password@localhost:5432/dlms?sslmode=disable"
go run ./cmd/seed     # sekali saja: membuat akun dan buku demo
go run ./cmd/api      # migrasi dijalankan otomatis saat start
```

Backend tidak membaca file `.env` secara otomatis. Set variabel di terminal seperti contoh di atas. Untuk mencoba tanpa database, pakai `DATABASE_URL=memory` (data disimpan di RAM dan akun demo langsung tersedia).

### 3. Frontend (terminal 2)

```bash
cd frontend
npm install
npm run dev
```

Buka **http://localhost:3000**. Buka lewat `localhost`, bukan alamat IP: dalam mode `npm run dev`, Next.js menolak membuka halaman dari alamat IP.

### Semua sekaligus dengan Docker

```bash
docker compose up --build
```

### Akun demo (setelah seed)

| Peran | Email | Password |
|---|---|---|
| Admin | `admin@dlms.local` | `AdminPass123!` |
| Petugas | `librarian@dlms.local` | `Librarian123!` |
| Anggota | `member@dlms.local` | `MemberPass123!` |
| Anggota | `reader@dlms.local` | `ReaderPass123!` |
| Anggota (KTM menunggu verifikasi) | `dewi@dlms.local` | `DewiPass123!` |

Siti (KTP) dan Budi (KTM) sudah terverifikasi, jadi bisa langsung meminjam. Dewi masih menunggu verifikasi untuk mencoba alur petugas di menu **Verifikasi**. Foto identitas demo hanya gambar contoh.

Jangan menjalankan seed di production, karena password demo tertulis di sini.

## Environment Variables

Contoh lengkap ada di `backend/.env.example`, `frontend/.env.example`, dan `.env.example` (root, untuk Docker Compose). Jangan pernah commit file `.env` berisi password asli.

**Backend**

| Variabel | Default | Keterangan |
|---|---|---|
| `DATABASE_URL` | (wajib) | URL PostgreSQL, atau `memory` untuk mode demo tanpa database |
| `PORT` | `8080` | Port server API |
| `FRONTEND_ORIGIN` | `http://localhost:3000` | Origin frontend yang diizinkan (CORS dan pemeriksaan Origin/CSRF) |
| `COOKIE_SECURE` | `false` | `true` di production (HTTPS) |
| `TRUST_PROXY` | `false` | `true` jika ada reverse proxy, agar rate limit membaca IP asli |
| `SESSION_TTL_HOURS` | `168` | Lama sesi login (jam) |
| `RATE_LIMIT_PER_MIN` | `120` | Batas request umum per IP per menit |
| `AUTH_RATE_LIMIT_PER_MIN` | `20` | Batas request login/registrasi per IP per menit |
| `OPENAPI_SPEC_PATH` | `../docs/openapi.yaml` | Lokasi file OpenAPI yang disajikan di `/docs` |

**Frontend**

| Variabel | Default | Keterangan |
|---|---|---|
| `API_INTERNAL_URL` | `http://localhost:8080` | Alamat API yang dituju proxy `/api/v1` milik Next.js |
| `NEXT_PUBLIC_API_BASE` | (kosong) | Kosongkan agar browser memakai proxy Next.js (satu origin) |

**Docker Compose / deployment** (`.env` di root)

| Variabel | Keterangan |
|---|---|
| `POSTGRES_PASSWORD` | Password user database `dlms` |
| `FRONTEND_ORIGIN`, `COOKIE_SECURE`, `TRUST_PROXY` | Diteruskan ke container API |

## Menjalankan Test

```bash
cd backend
go test ./...                                   # semua test
go test -race ./...                             # dengan race detector
go test -coverpkg=./internal/concepts/...,./internal/syncs/... \
        -coverprofile=coverage.out ./internal/...
go tool cover -func=coverage.out | tail -1      # total coverage

cd ../frontend
npm run lint
npx tsc --noEmit
npm run build
```

### Ringkasan Coverage Terbaru

Diukur 14 Desember 2026 (statement coverage, `go test -coverpkg`):

| Lapisan | Coverage | Target |
|---|---|---|
| Concept + sync (`internal/concepts/...`, `internal/syncs`) | **62.0%** | 60% (M3) ✔, 80% (M6 — butuh integration test PostgreSQL untuk `pg_store.go`) |
| API handler (`internal/api`) | **76.2%** | 70% (M6) ✔ |

Test yang ada saat ini meliputi:
- **Unit test per concept** (minimal 5 test di setiap 9 package `backend/internal/concepts/*`: `catalog`, `circulation`, `ebook`, `identity`, `readinglist`, `reservation`, `review`, `session`, `verification`).
- **Test sync** di `backend/internal/syncs/*_test.go` (`holds_test.go`, `verification_test.go`, `ebook_review_test.go`, `readinglist_test.go`, `password_reset_test.go`).
- **HTTP handler test** di `backend/internal/api/server_test.go` (healthz, docs, CORS, rate limit, auth/CSRF, verifikasi KTP/KTM, katalog, e-book, sirkulasi, reservasi, ulasan, daftar bacaan, dashboard, dan laporan admin).

**Belum ada:** integration test dengan PostgreSQL (untuk mencakup `pg_store.go`), end-to-end test Playwright, dan workflow CI GitHub Actions.

## Deployment

1. Salin `.env.example` (root) menjadi `.env`, lalu isi `POSTGRES_PASSWORD` yang kuat, `FRONTEND_ORIGIN` dengan domain publik, `COOKIE_SECURE=true`, dan `TRUST_PROXY=true`.
2. Jalankan `docker compose up -d --build`. Migrasi database berjalan otomatis saat API start.
3. Pasang HTTPS di depan port 3000 (Nginx atau Caddy dengan Let's Encrypt). API (8080) dan PostgreSQL (5432) hanya terbuka di localhost; browser memanggil API lewat proxy `/api/v1` milik Next.js.
4. Buat akun admin pertama: daftar seperti biasa, lalu
   `docker compose exec postgres psql -U dlms -d dlms -c "UPDATE users SET role='admin' WHERE email='kamu@example.com';"`

## Verifikasi Identitas dan Akun

- Pendaftaran anggota wajib menyertakan **KTP** (NIK 16 angka, kode provinsi dan tanggal lahir dicek) atau **KTM** (NIM 5–20 huruf/angka + nama kampus), beserta foto kartu JPG/PNG maks. 2 MB. Foto dikompres otomatis di browser dan jenis filenya dicek ulang dari isi file di server.
- Satu nomor identitas hanya boleh dipakai satu akun. Akun baru langsung bisa masuk dan menjelajah katalog, tetapi **pinjam dan reservasi baru terbuka setelah petugas/admin menyetujui** identitasnya di menu **Verifikasi** (sync: Verification menjaga Circulation dan Reservation).
- Jika ditolak, petugas wajib menulis alasan; anggota melihat alasannya dan bisa mengunggah ulang dari halaman Profil. Foto hanya bisa dibuka petugas/admin (`Cache-Control: no-store`), dan anggota hanya melihat nomornya dalam bentuk tersamar.
- Semua pengguna bisa **ganti kata sandi** di halaman Profil (kata sandi lama wajib, minimal 8 karakter berisi huruf dan angka). Setelah diganti, semua sesi di perangkat lain otomatis keluar.

## E-book, Rating, dan Reservasi untuk Petugas

- **E-book (baca online):** petugas/admin mengunggah PDF (maks. 15 MB) dari halaman detail buku, bisa diganti atau dihapus. Anggota yang KTP/KTM-nya sudah diverifikasi, serta petugas/admin, bisa langsung membaca lewat tombol **Baca e-book** tanpa meminjam. Pembaca memakai pdf.js sehingga juga berjalan di HP, dan halaman terakhir diingat di browser. Katalog punya filter **Ada e-book** dan lencana E-book di kartu buku. Tiga buku demo sudah berisi contoh e-book (catatan belajar singkat, bukan isi buku asli).
- **Rating dan ulasan** hanya bisa diberikan anggota yang pernah meminjam buku tersebut, dihitung sejak buku diserahkan petugas (status aktif, terlambat, atau sudah kembali). Pengajuan yang masih *pending* belum cukup, dan akun petugas/admin tidak memberi rating.
- **Reservasi untuk petugas:** menu **Reservasi** menampilkan semua antrean anggota (Siap diklaim dengan sisa waktu klaim, Menunggu giliran, Selesai/batal), bisa dicari per anggota atau judul, dan petugas bisa membatalkan reservasi. Salinan dari reservasi siap yang dibatalkan diteruskan ke antrean berikutnya.
- **Daftar bacaan publik** hanya bisa dibuat petugas dan admin, dan tampil ke anggota sebagai **Rekomendasi petugas**. Daftar bacaan anggota selalu pribadi; migrasi `00007` menjadikan pribadi daftar publik lama milik anggota.
- Untuk petugas dan admin, tombol dan teks yang ditujukan untuk anggota (misalnya "Lihat Pinjaman Saya") di beranda diganti dengan tautan ke Meja Petugas atau Dasbor.

## Aturan Sirkulasi

- Pengajuan pinjam berstatus *pending*. Masa pinjam 7 hari dimulai saat petugas mengonfirmasi serah terima fisik. Perpanjangan maksimal 1 kali (+7 hari) dan ditolak jika ada anggota lain yang mengantre.
- Saat salinan kembali, salinan itu langsung disisihkan untuk antrean reservasi terdepan. Anggota tersebut punya 48 jam untuk mengklaim; setelah itu giliran pindah ke anggota berikutnya atau salinan kembali ke rak.
- Buku **hilang** menutup pinjaman dan mengurangi jumlah salinan; buku **rusak** tetap dipinjam sampai pengembaliannya dikonfirmasi. Kompensasi yang belum lunas tetap muncul di Meja Petugas.
- Buku hanya bisa dihapus jika semua salinan ada di rak. Ulasan, reservasi, dan entri daftar bacaan untuk buku itu ikut dibersihkan oleh sync `DeleteBook`; riwayat pinjaman tetap disimpan.

## Peran dan Hak Akses (ringkas)

| Aksi | Pengunjung | Anggota | Petugas | Admin |
|---|:-:|:-:|:-:|:-:|
| Lihat katalog dan detail buku | ✔ | ✔ | ✔ | ✔ |
| Pinjam, reservasi, klaim reservasi | | ✔ (setelah identitas diverifikasi) | | |
| Ganti kata sandi sendiri | | ✔ | ✔ | ✔ |
| Periksa dan setujui/tolak KTP/KTM anggota | | | ✔ | ✔ |
| Tulis ulasan dan rating | | ✔ (setelah meminjam buku itu) | | |
| Buat daftar bacaan pribadi | | ✔ | ✔ | ✔ |
| Publikasikan daftar bacaan (rekomendasi untuk semua anggota) | | | ✔ | ✔ |
| Baca e-book online | | ✔ (setelah identitas diverifikasi) | ✔ | ✔ |
| Unggah, ganti, hapus e-book | | | ✔ | ✔ |
| Lihat dan batalkan reservasi semua anggota | | | ✔ | ✔ |
| Serah terima, pengembalian, insiden, kompensasi | | | ✔ | ✔ |
| Kelola buku dan kategori | | | ✔ | ✔ |
| Riwayat peminjaman semua anggota | | | ✔ | ✔ |
| Laporan sirkulasi (CSV/PDF) | | | | ✔ |
| Kelola akun dan peran pengguna | | | | ✔ |

Semua pemeriksaan hak akses dilakukan di API Go, bukan hanya dengan menyembunyikan tombol di frontend.

## Dokumen

| Dokumen | Lokasi | Status |
|---|---|---|
| Data model: ERD per concept dan data dictionary (B7, C4) | [`docs/erd.md`](docs/erd.md) | ✔ |
| Kontrak API OpenAPI 3 (C5) | [`docs/openapi.yaml`](docs/openapi.yaml) | ✔ |
| Arah desain visual / style guide (C6) | [`DESIGN.md`](DESIGN.md) | ✔ (pindahkan ke `/docs` bila perlu) |
| Part A: Problem and Values | [`docs/part-a.md`](docs/part-a.md) | ✔ |
| Part B: Functional Design (concept, sync, site map, user flow, wireframe) | [`docs/part-b.md`](docs/part-b.md) | ✔ |
| Tabel hak akses lengkap (C3) | [`docs/permissions.md`](docs/permissions.md) | ✔ |
| Diagram arsitektur (C2) | [`docs/architecture.md`](docs/architecture.md) | ✔ |
| Laporan usability test D1 dan D2, VSD revisit D3 | [`docs/usability.md`](docs/usability.md) | ✔ |
| Log mingguan | [`docs/weekly.md`](docs/weekly.md) | ✔ |
| Log penggunaan AI dan AI Use Report (Part E) | [`docs/ai-log.md`](docs/ai-log.md), [`docs/ai-use-report.md`](docs/ai-use-report.md) | ✔ |
