# Part B: Functional Design

**Proyek:** DLMS (Digital Library Management System)  
**Tim:** Kelompok 10, Fakultas Teknik, Universitas Widya Mandala Surabaya  
**Referensi Data Model:** [`docs/erd.md`](erd.md) | **Kontrak API:** [`docs/openapi.yaml`](openapi.yaml)

---

## 1. Desain Concept (9 Concept Mandiri)

Arsitektur backend DLMS memisahkan logika domain menjadi **9 concept independen** di `backend/internal/concepts/`. Setiap concept hanya mengelola tabelnya sendiri dan **tidak pernah mengimpor concept lain**.

| # | Concept | Tujuan (*Purpose*) | State Utama (Tabel) | Aksi Inti |
|---|---|---|---|---|
| 1 | **Identity** | Mengelola akun pengguna, kredensial, peran (`member`, `librarian`, `admin`), status aktif, dan reset kata sandi | `users`, `password_resets` | `Register`, `Authenticate`, `UpdateProfile`, `ChangePassword`, `RequestPasswordReset`, `ResetPassword`, `SetRole`, `SetActive` |
| 2 | **Session** | Mengelola sesi login berbasis token cookie `HttpOnly` dan token CSRF | `sessions` | `Create`, `Validate`, `Revoke`, `RevokeAllForUser` |
| 3 | **Catalog** | Menyimpan data bibliografi buku, jumlah salinan fisik, dan kategori/tag | `books`, `tags`, `book_tags` | `CreateBook`, `UpdateBook`, `DeleteBook`, `ListBooks`, `DecrementAvailable`, `IncrementAvailable`, `SetBookTags` |
| 4 | **Circulation** | Mengatur siklus hidup pinjaman fisik, perpanjangan, pengembalian, denda, dan insiden rusak/hilang | `loans` | `CreatePendingLoan`, `ConfirmHandover`, `RejectLoan`, `RenewLoan`, `ReturnBook`, `RecordIncident`, `SettleCompensation` |
| 5 | **Reservation** | Mengatur antrean FIFO saat stok habis dan jendela klaim 48 jam | `reservations` | `Enqueue`, `PromoteNext`, `Claim`, `Cancel`, `ExpireReadyHolds` |
| 6 | **Review** | Menyimpan rating 1 sampai 5 bintang serta ulasan buku dari anggota | `reviews` | `UpsertReview`, `DeleteReview`, `ListByBook`, `DeleteByBook` |
| 7 | **ReadingList** | Mengelola daftar bacaan pribadi anggota dan rekomendasi publik petugas | `reading_lists`, `reading_list_items` | `CreateList`, `UpdateList`, `DeleteList`, `AddItem`, `RemoveItem`, `RemoveBookFromAllLists` |
| 8 | **Verification** | Memvalidasi dokumen KTP/KTM anggota sebelum akses pinjam, reservasi, dan e-book dibuka | `identity_verifications` | `Submit`, `Resubmit`, `Approve`, `Reject`, `GetByUser`, `GetDocument` |
| 9 | **Ebook** | Menyimpan dan menyajikan file PDF e-book (maks. 15 MB) yang melekat pada sebuah judul buku | `ebooks` | `Upload`, `GetMetadata`, `GetContent`, `DeleteByBook` |

---

## 2. Desain Sinkronisasi (*Syncs*)

Seluruh aturan lintas-concept dikoordinasikan di `backend/internal/syncs/`.

| Kelompok | Sync Method | Concept Terlibat | Aturan & Koordinasi |
|---|---|---|---|
| **Autentikasi & Akun** | `RegisterUser` | Identity, Verification, Session | Mendaftarkan akun `member`, memvalidasi & menyimpan foto KTP/KTM (unik per nomor identitas), lalu membuat sesi login pertama |
| | `LoginUser` / `LogoutUser` | Identity, Session | Memverifikasi password (`bcrypt`) lalu membuat atau mencabut sesi |
| | `ChangePassword` / `ResetPassword` | Identity, Session | Memperbarui kata sandi lalu mencabut semua sesi lama milik pengguna tersebut |
| | `SetUserStatus` | Identity, Session | Menonaktifkan akun sekaligus mencabut seluruh sesi aktifnya |
| **Verifikasi Identitas** | `ReviewVerification` | Identity, Verification | Hanya `librarian`/`admin`; menyetujui atau menolak KTP/KTM (alasan wajib saat menolak) |
| | `ResubmitVerification` | Verification | Anggota yang ditolak dapat mengunggah ulang foto identitas |
| **Sirkulasi Fisik** | `BorrowBook` | Identity, Verification, Catalog, Circulation, Reservation | Memastikan peminjam adalah `member` terverifikasi, kuota < 5 pinjaman aktif, tidak ada pinjaman/hold ganda pada buku yang sama, mengurangi `available_copies`, dan membuat pinjaman `pending` |
| | `ConfirmHandover` | Identity, Circulation | Petugas mengonfirmasi serah terima fisik; masa pinjam 7 hari mulai dihitung dari waktu konfirmasi |
| | `RejectLoan` | Identity, Catalog, Circulation, Reservation | Petugas menolak pengajuan `pending`; salinan dilepas kembali ke antrean terdepan atau rak (`releaseCopy`) |
| | `RenewLoan` | Circulation, Reservation | Memperpanjang pinjaman aktif 1 kali (+7 hari) hanya jika belum jatuh tempo dan tidak ada anggota lain yang mengantre |
| | `ReturnBook` | Identity, Catalog, Circulation, Reservation | Mencatat pengembalian, menghitung denda keterlambatan (Rp3.000/hari), lalu menyisihkan salinan untuk antrean #1 selama 48 jam atau mengembalikan ke rak |
| | `RecordLoanIncident` / `SettleLoanCompensation` | Identity, Catalog, Circulation | Mencatat buku rusak/hilang beserta nominal kompensasi; buku hilang mengurangi `total_copies` |
| **Reservasi & Antrean** | `PlaceReservation` | Identity, Verification, Catalog, Circulation, Reservation | Hanya saat `available_copies == 0` dan anggota tidak sedang meminjam buku tersebut |
| | `ClaimReservation` | Verification, Circulation, Reservation | Mengubah reservasi berstatus `ready` menjadi pinjaman `pending` dalam batas 48 jam |
| | `CancelReservation` | Identity, Catalog, Reservation | Membatalkan antrean; jika statusnya `ready`, salinan diteruskan ke antrean berikutnya atau kembali ke rak |
| | `ExpireStaleHolds` | Catalog, Reservation | Worker latar belakang tiap 1 menit yang melepas reservasi `ready` yang melewati batas 48 jam |
| **Katalog, E-book, Ulasan & Daftar** | `UploadEbook` / `RemoveEbook` / `OpenEbook` | Identity, Verification, Catalog, Ebook | Staf mengunggah/menghapus PDF; anggota terverifikasi dan staf dapat membaca langsung tanpa meminjam |
| | `SubmitReview` / `DeleteReview` | Identity, Circulation, Review | Hanya anggota yang pernah meminjam buku tersebut (bukan `pending` dan bukan staf) yang boleh memberi rating |
| | `CreateReadingList` / `UpdateReadingList` | Identity, ReadingList | Anggota hanya boleh membuat daftar pribadi; daftar publik (*Rekomendasi petugas*) khusus `librarian`/`admin` |
| | `DeleteBook` | Catalog, Circulation, Reservation, Review, ReadingList, Ebook | Ditolak bila masih ada salinan dipinjam; membersihkan reservasi, ulasan, item daftar bacaan, dan e-book terkait tanpa menghapus arsip pinjaman |
| **Dasbor & Laporan** | `GetDashboard` / `StaffOverview` / `BuildReport` | Identity, Catalog, Circulation, Reservation, ReadingList, Verification | Mengagregasi ringkasan ruang baca anggota, antrean kerja petugas, dan laporan sirkulasi admin (CSV/PDF) |

---

## 3. Site Map (Peta Halaman)

```mermaid
flowchart TD
    Root["/ (Beranda Publik)"] --> Catalog["/catalog (Katalog Buku)"]
    Root --> Auth["Autentikasi"]
    Root --> Member["Area Anggota (Login)"]
    Root --> Staff["Area Petugas & Admin"]

    Catalog --> BookDetail["/catalog/[id] (Detail Buku & Ulasan)"]
    BookDetail --> EbookReader["/catalog/[id]/baca (Pembaca E-book PDF)"]

    Auth --> Login["/login"]
    Auth --> Register["/register (Daftar + Upload KTP/KTM)"]
    Auth --> Forgot["/forgot-password"]
    Auth --> Reset["/reset-password"]

    Member --> Dashboard["/dashboard (Ruang Baca / Dasbor Staf)"]
    Member --> Loans["/loans (Pinjaman Saya)"]
    Member --> Reservations["/reservations (Reservasi & Antrean)"]
    Member --> Lists["/lists (Daftar Bacaan)"]
    Lists --> ListDetail["/lists/[id] (Detail Daftar Bacaan)"]
    Member --> Profile["/profile (Profil, Ganti Sandi, Status KTP/KTM)"]

    Staff --> Librarian["/librarian (Meja Petugas & Kelola Buku)"]
    Staff --> Verifications["/verifications (Verifikasi KTP/KTM)"]
    Staff --> History["/history (Riwayat Sirkulasi)"]
    Staff --> AdminUsers["/admin/users (Kelola Pengguna - Admin)"]
    Staff --> AdminReports["/admin/reports (Laporan CSV & PDF - Admin)"]
```

---

## 4. User Flow Utama

### 4.1 Alur Registrasi & Verifikasi Identitas (KTP/KTM)

```mermaid
flowchart LR
    A["Pengunjung buka /register"] --> B["Isi data akun + pilih KTP/KTM + upload foto"]
    B --> C["Kompres foto di browser & kirim ke API"]
    C --> D["Validasi NIK/NIM & tipe file biner"]
    D --> E["Akun aktif (status verifikasi: pending)"]
    E --> F["Petugas buka /verifications"]
    F --> G{"Disetujui?"}
    G -->|Ya| H["Status: verified (pinjam, reservasi & e-book terbuka)"]
    G -->|Tidak + alasan wajib| I["Status: rejected"]
    I --> J["Anggota lihat alasan di /profile & unggah ulang"]
    J --> F
```

### 4.2 Alur Peminjaman, Perpanjangan, & Pengembalian Buku Fisik

```mermaid
flowchart LR
    A["Anggota cari buku di /catalog"] --> B{"Stok > 0?"}
    B -->|Ya| C["Klik Ajukan Pinjam (status: pending, stok -1)"]
    C --> D["Datang ke meja petugas"]
    D --> E{"Petugas proses di /librarian"}
    E -->|Konfirmasi serah terima| F["Status: active (masa pinjam 7 hari)"]
    E -->|Tolak / batal diambil| G["Status: rejected (stok dilepas)"]
    F --> H{"Perpanjang (+7 hari)?"}
    H -->|Ya & tidak ada antrean| I["Jatuh tempo +7 hari (maks. 1x)"]
    H -->|Ada antrean| J["Perpanjangan ditolak"]
    F --> K["Kembalikan buku ke petugas"]
    I --> K
    K --> L["Hitung denda Rp3.000/hari jika terlambat"]
    L --> M["Salinan masuk antrean #1 atau kembali ke rak"]
```

### 4.3 Alur Antrean Reservasi & Jendela Klaim 48 Jam

```mermaid
flowchart LR
    A["Stok buku = 0"] --> B["Anggota klik Masuk Antrean (status: waiting)"]
    B --> C["Salinan dikembalikan di meja petugas"]
    C --> D["Sistem promosi antrean #1 -> status: ready (batas 48 jam)"]
    D --> E{"Diklaim dalam 48 jam?"}
    E -->|Ya di /reservations| F["Berubah jadi pinjaman pending -> ambil di meja petugas"]
    E -->|Lewat 48 jam| G["Worker ExpireStaleHolds lepas hold"]
    G --> H["Promosi antrean berikutnya atau stok +1 ke rak"]
```

---

## 5. Wireframe (Lo-Fi)

Desain wireframe lo-fi lengkap kelompok kami (24 layar mencakup Autentikasi, Anggota, Petugas, dan Admin) tersedia di Figma:

- **Figma Lo-Fi Wireframe:** [Digital Library — Lo-Fi Wireframe (Figma)](https://www.figma.com/design/ovWo4xOiRj9ueQ3CzDgmmD/Digital-Libary?node-id=0-1&t=kyuLDqu5hFdxDws4-1)

Berikut cuplikan 8 layar utama yang diekspor langsung dari file Figma tim:

### 5.1 Autentikasi (Login)
![Lo-Fi Login](wireframes/01-login.png)

### 5.2 Anggota — Beranda
![Lo-Fi User Beranda](wireframes/02-user-beranda.png)

### 5.3 Anggota — Katalog Buku
![Lo-Fi User Katalog Buku](wireframes/03-user-katalog.png)

### 5.4 Anggota — Detail Buku
![Lo-Fi User Detail Buku](wireframes/04-user-detail-buku.png)

### 5.5 Anggota — Pinjaman Saya
![Lo-Fi User Pinjaman Saya](wireframes/05-user-pinjaman.png)

### 5.6 Anggota — Baca E-book
![Lo-Fi User Baca Buku](wireframes/06-user-baca-buku.png)

### 5.7 Petugas — Meja Sirkulasi
![Lo-Fi Petugas Sirkulasi](wireframes/07-petugas-sirkulasi.png)

### 5.8 Admin — Laporan Sirkulasi
![Lo-Fi Admin Laporan](wireframes/08-admin-laporan.png)
