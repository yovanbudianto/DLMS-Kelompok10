# Tabel Hak Akses Lengkap (C3)

**Proyek:** DLMS (Digital Library Management System)  
**Tim:** Kelompok 10, Fakultas Teknik, Universitas Widya Mandala Surabaya  
**Sumber Implementasi:** `backend/internal/api/server.go`, `backend/internal/api/middleware.go`, dan `backend/internal/syncs/`

---

## 1. Definisi Peran (*Roles*)

| Peran | Kode di Backend | Deskripsi |
|---|---|---|
| **Pengunjung** | *(tanpa sesi)* | Pengguna yang belum login. Hanya dapat melihat katalog publik, detail buku, ulasan, tag, dan mendaftar/login. |
| **Anggota (Belum Terverifikasi)** | `member` (`verification != verified`) | Anggota baru yang KTP/KTM-nya masih berstatus `pending` atau `rejected`. Sudah bisa login, menyusun daftar bacaan pribadi, dan mengunggah ulang identitas, tetapi **belum bisa** meminjam buku, mereservasi, atau membaca e-book. |
| **Anggota (Terverifikasi)** | `member` (`verification == verified`) | Anggota dengan identitas KTP/KTM yang sudah disetujui petugas/admin. Dapat meminjam buku (maks. 5), memperpanjang, masuk antrean reservasi, membaca e-book, dan menulis ulasan untuk buku yang pernah dipinjam. |
| **Petugas** | `librarian` | Staf operasional perpustakaan. Mengelola katalog, e-book, verifikasi KTP/KTM, serah terima/pengembalian/insiden pinjaman, antrean reservasi semua anggota, riwayat sirkulasi, dan daftar bacaan publik. **Tidak boleh** meminjam buku atau memberi rating atas akun staf. |
| **Administrator** | `admin` | Memiliki seluruh hak akses `librarian`, ditambah pengelolaan peran & status aktif pengguna serta laporan sirkulasi (ringkasan & ekspor CSV/PDF). |

---

## 2. Lapisan Penegakan Hak Akses (Defense in Depth)

Seluruh pemeriksaan hak akses ditegakkan di **API Go** (tidak hanya menyembunyikan tombol di frontend):

1. **Autentikasi Sesi (`requireAuthMiddleware`)**: Memvalidasi cookie sesi `HttpOnly` terhadap tabel `sessions` dan memastikan akun `is_active == true`. Jika gagal → `401 Unauthorized`.
2. **Proteksi CSRF & Origin**: Setiap request mutasi (`POST`, `PUT`, `PATCH`, `DELETE`) pada sesi terautentikasi wajib menyertakan header `X-CSRF-Token` yang cocok dengan sesi dan origin yang diizinkan (`FRONTEND_ORIGIN`).
3. **Pemeriksaan Peran (`requireRoles`)**: Middleware router mengelompokkan endpoint khusus `librarian`/`admin` dan khusus `admin`. Jika peran tidak cocok → `403 Forbidden`.
4. **Pemeriksaan Aturan Domain & Kepemilikan (di `internal/syncs`)**:
   - **Kepemilikan (*Ownership*)**: Anggota hanya dapat melihat/memperpanjang pinjamannya sendiri, membatalkan/mengklaim reservasinya sendiri, menghapus ulasannya sendiri, dan mengubah daftar bacaannya sendiri.
   - **Syarat Verifikasi Identitas**: `BorrowBook`, `PlaceReservation`, `ClaimReservation`, dan `OpenEbook` (khusus `member`) mewajibkan status verifikasi `verified`.
   - **Larangan Staf Meminjam & Mengulas**: `ensureMemberBorrower` dan `SubmitReview` menolak akun `librarian`/`admin`.
   - **Syarat Peminjam untuk Rating**: `SubmitReview` hanya mengizinkan anggota yang memiliki riwayat pinjaman sah pada buku tersebut (status `active`, `overdue`, atau `returned`, bukan `pending`).
5. **Rate Limiting per IP**: Umum `120 req/menit` (`apiLimiter`), dan khusus autentikasi/ganti sandi `20 req/menit` (`authLimiter`).

---

## 3. Matriks Hak Akses Lengkap per Endpoint API

Keterangan simbol: **✔** = diizinkan | **✔*** = diizinkan dengan syarat kepemilikan/domain (lihat kolom Catatan) | **—** = ditolak (`401` / `403`).

### 3.1 Sistem, Dokumentasi, & Autentikasi

| Method | Endpoint | Guest | Member (Unverified) | Member (Verified) | Librarian | Admin | Catatan / Aturan Khusus |
|---|---|:-:|:-:|:-:|:-:|:-:|---|
| `GET` | `/healthz` | ✔ | ✔ | ✔ | ✔ | ✔ | Cek kesehatan server & DB |
| `GET` | `/docs`, `/docs/openapi.yaml` | ✔ | ✔ | ✔ | ✔ | ✔ | Spesifikasi OpenAPI 3 |
| `POST` | `/api/v1/auth/register` | ✔ | — | — | — | — | Rate-limited (`20/mnt`); wajib KTP/KTM + foto |
| `POST` | `/api/v1/auth/login` | ✔ | ✔ | ✔ | ✔ | ✔ | Rate-limited (`20/mnt`) |
| `POST` | `/api/v1/auth/forgot-password` | ✔ | ✔ | ✔ | ✔ | ✔ | Rate-limited (`20/mnt`) |
| `POST` | `/api/v1/auth/reset-password` | ✔ | ✔ | ✔ | ✔ | ✔ | Token sekali pakai; mencabut semua sesi lama |
| `POST` | `/api/v1/auth/logout` | — | ✔ | ✔ | ✔ | ✔ | Mencabut sesi aktif saat ini |
| `GET` | `/api/v1/auth/me` | — | ✔ | ✔ | ✔ | ✔ | Data profil pengguna yang sedang login |
| `PATCH` | `/api/v1/auth/me` | — | ✔ | ✔ | ✔ | ✔ | Ubah nama profil sendiri |
| `POST` | `/api/v1/auth/password` | — | ✔ | ✔ | ✔ | ✔ | Rate-limited; mencabut sesi perangkat lain |
| `GET` | `/api/v1/dashboard` | — | ✔ | ✔ | ✔ | ✔ | Ringkasan ruang baca sesuai aktor |

### 3.2 Katalog, Tag, & E-book

| Method | Endpoint | Guest | Member (Unverified) | Member (Verified) | Librarian | Admin | Catatan / Aturan Khusus |
|---|---|:-:|:-:|:-:|:-:|:-:|---|
| `GET` | `/api/v1/books` | ✔ | ✔ | ✔ | ✔ | ✔ | Pencarian, filter stok, tag, dan `ebook=true` |
| `GET` | `/api/v1/books/{id}` | ✔ | ✔ | ✔ | ✔ | ✔ | Opsional sesi untuk konteks pinjaman/ulasan |
| `GET` | `/api/v1/tags` | ✔ | ✔ | ✔ | ✔ | ✔ | Daftar semua topik/tag |
| `GET` | `/api/v1/books/{id}/ebook` | — | — | ✔ | ✔ | ✔ | Streaming PDF; anggota wajib terverifikasi |
| `POST` | `/api/v1/books` | — | — | — | ✔ | ✔ | Tambah judul buku baru |
| `PATCH` | `/api/v1/books/{id}` | — | — | — | ✔ | ✔ | Ubah metadata & jumlah salinan buku |
| `DELETE` | `/api/v1/books/{id}` | — | — | — | ✔ | ✔ | Ditolak jika masih ada salinan sedang dipinjam |
| `POST` | `/api/v1/tags` | — | — | — | ✔ | ✔ | Buat tag/kategori baru |
| `PUT` | `/api/v1/books/{id}/tags` | — | — | — | ✔ | ✔ | Atur tag untuk sebuah buku |
| `PUT` | `/api/v1/books/{id}/ebook` | — | — | — | ✔ | ✔ | Unggah/ganti PDF e-book (maks. 15 MB) |
| `DELETE` | `/api/v1/books/{id}/ebook` | — | — | — | ✔ | ✔ | Hapus e-book dari buku |

### 3.3 Verifikasi Identitas (KTP/KTM)

| Method | Endpoint | Guest | Member (Unverified) | Member (Verified) | Librarian | Admin | Catatan / Aturan Khusus |
|---|---|:-:|:-:|:-:|:-:|:-:|---|
| `GET` | `/api/v1/verification/me` | — | ✔ | ✔ | ✔ | ✔ | Status verifikasi sendiri (nomor identitas tersamar) |
| `POST` | `/api/v1/verification/me` | — | ✔* | — | — | — | Hanya untuk unggah ulang saat status `rejected` |
| `GET` | `/api/v1/verifications` | — | — | — | ✔ | ✔ | Daftar pengajuan identitas anggota |
| `GET` | `/api/v1/verifications/{id}/document` | — | — | — | ✔ | ✔ | Foto KTP/KTM asli (`Cache-Control: no-store`) |
| `POST` | `/api/v1/verifications/{id}/approve` | — | — | — | ✔ | ✔ | Menyetujui identitas anggota |
| `POST` | `/api/v1/verifications/{id}/reject` | — | — | — | ✔ | ✔ | Menolak identitas (alasan wajib diisi) |

### 3.4 Sirkulasi Pinjaman (*Loans*)

| Method | Endpoint | Guest | Member (Unverified) | Member (Verified) | Librarian | Admin | Catatan / Aturan Khusus |
|---|---|:-:|:-:|:-:|:-:|:-:|---|
| `GET` | `/api/v1/loans` | — | ✔* | ✔* | ✔ | ✔ | Anggota hanya melihat miliknya; staf bisa `scope=all` |
| `POST` | `/api/v1/loans` | — | — | ✔* | — | — | Khusus anggota terverifikasi; maks. 5 aktif; tanpa duplikat |
| `POST` | `/api/v1/loans/{id}/renew` | — | — | ✔* | — | — | Hanya milik sendiri, maks. 1x (+7 hari), tanpa antrean |
| `POST` | `/api/v1/loans/{id}/handover` | — | — | — | ✔ | ✔ | Konfirmasi serah terima fisik (`pending` → `active`) |
| `POST` | `/api/v1/loans/{id}/reject` | — | — | — | ✔ | ✔ | Tolak pinjaman `pending` & lepas salinan |
| `POST` | `/api/v1/loans/{id}/return` | — | — | — | ✔ | ✔ | Proses pengembalian, hitung denda, promosi antrean #1 |
| `POST` | `/api/v1/loans/{id}/incident` | — | — | — | ✔ | ✔ | Catat insiden buku rusak/hilang & kompensasi |
| `PATCH` | `/api/v1/loans/{id}/compensation` | — | — | — | ✔ | ✔ | Tandai kompensasi/denda lunas |
| `GET` | `/api/v1/staff/overview` | — | — | — | ✔ | ✔ | Ringkasan antrean kerja meja petugas |

### 3.5 Reservasi & Antrean (*Holds*)

| Method | Endpoint | Guest | Member (Unverified) | Member (Verified) | Librarian | Admin | Catatan / Aturan Khusus |
|---|---|:-:|:-:|:-:|:-:|:-:|---|
| `GET` | `/api/v1/reservations` | — | ✔* | ✔* | ✔ | ✔ | Anggota hanya miliknya; staf bisa `scope=all` |
| `POST` | `/api/v1/reservations` | — | — | ✔* | — | — | Khusus anggota terverifikasi saat stok = 0 |
| `POST` | `/api/v1/reservations/{id}/claim` | — | — | ✔* | — | — | Hanya pemilik saat status `ready` (dalam 48 jam) |
| `POST` | `/api/v1/reservations/{id}/cancel` | — | ✔* | ✔* | ✔ | ✔ | Anggota hanya miliknya; staf boleh membatalkan semua |

### 3.6 Ulasan & Daftar Bacaan (*Reviews & Reading Lists*)

| Method | Endpoint | Guest | Member (Unverified) | Member (Verified) | Librarian | Admin | Catatan / Aturan Khusus |
|---|---|:-:|:-:|:-:|:-:|:-:|---|
| `GET` | `/api/v1/books/{id}/reviews` | ✔ | ✔ | ✔ | ✔ | ✔ | Daftar ulasan publik buku |
| `POST` | `/api/v1/books/{id}/reviews` | — | — | ✔* | — | — | Hanya anggota yang pernah meminjam buku tersebut |
| `DELETE` | `/api/v1/reviews/{id}` | — | ✔* | ✔* | ✔ | ✔ | Pemilik ulasan atau staf (`librarian`/`admin`) |
| `GET` | `/api/v1/lists` | — | ✔ | ✔ | ✔ | ✔ | Daftar milik sendiri + rekomendasi publik staf |
| `POST` | `/api/v1/lists` | — | ✔* | ✔* | ✔ | ✔ | Anggota hanya pribadi; `is_public=true` khusus staf |
| `GET` | `/api/v1/lists/{id}` | — | ✔* | ✔* | ✔* | ✔* | Pemilik daftar atau daftar publik staf |
| `PATCH` | `/api/v1/lists/{id}` | — | ✔* | ✔* | ✔* | ✔* | Hanya pemilik; publikasi tetap khusus staf |
| `DELETE` | `/api/v1/lists/{id}` | — | ✔* | ✔* | ✔* | ✔* | Hanya pemilik daftar |
| `POST` | `/api/v1/lists/{id}/items` | — | ✔* | ✔* | ✔* | ✔* | Tambah buku + catatan (hanya pemilik daftar) |
| `DELETE` | `/api/v1/lists/{id}/items/{bookId}` | — | ✔* | ✔* | ✔* | ✔* | Hapus buku dari daftar (hanya pemilik daftar) |

### 3.7 Administrasi Pengguna & Laporan (Khusus Admin)

| Method | Endpoint | Guest | Member (Unverified) | Member (Verified) | Librarian | Admin | Catatan / Aturan Khusus |
|---|---|:-:|:-:|:-:|:-:|:-:|---|
| `GET` | `/api/v1/users` | — | — | — | — | ✔ | Direktori seluruh akun pengguna |
| `PATCH` | `/api/v1/users/{id}/role` | — | — | — | — | ✔ | Ubah peran (`member`/`librarian`/`admin`) |
| `PATCH` | `/api/v1/users/{id}/status` | — | — | — | — | ✔ | Aktifkan/nonaktifkan akun (nonaktif = cabut semua sesi) |
| `GET` | `/api/v1/reports/summary` | — | — | — | — | ✔ | Statistik sirkulasi per periode (untuk tampilan & cetak PDF) |
| `GET` | `/api/v1/reports/loans.csv` | — | — | — | — | ✔ | Unduh arsip laporan sirkulasi format CSV |

---

## 4. Matriks Akses Halaman Frontend

| Rute Halaman | Guest | Member | Librarian | Admin |
|---|:-:|:-:|:-:|:-:|
| `/`, `/catalog`, `/catalog/[id]` | ✔ | ✔ | ✔ | ✔ |
| `/login`, `/register`, `/forgot-password`, `/reset-password` | ✔ | ✔ | ✔ | ✔ |
| `/catalog/[id]/baca` | — | ✔ *(terverifikasi)* | ✔ | ✔ |
| `/dashboard`, `/lists`, `/lists/[id]`, `/profile` | — | ✔ | ✔ | ✔ |
| `/loans` | — | ✔ | *(dialihkan ke Meja Petugas)* | *(dialihkan ke Meja Petugas)* |
| `/reservations` | — | ✔ *(milik sendiri)* | ✔ *(semua antrean)* | ✔ *(semua antrean)* |
| `/librarian`, `/verifications`, `/history` | — | — | ✔ | ✔ |
| `/admin/users`, `/admin/reports` | — | — | — | ✔ |
