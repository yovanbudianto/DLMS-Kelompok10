# Log Mingguan Tim (Weekly Log)

**Proyek:** DLMS (Digital Library Management System)  
**Tim:** Kelompok 10, Fakultas Teknik, Universitas Widya Mandala Surabaya

| Anggota | NIM | Peran Tim | Fokus Utama |
|---|---|---|---|
| **Fino Teguh Y** | 5803025003 | Project Lead | Concept `Catalog`, integrasi sistem, deployment, dokumentasi |
| **Bendictus Rendra A.P.P** | 5803025019 | Backend Lead (QA & DevOps) | Concept `Reservation`, arsitektur Go `concepts` + `syncs`, migrasi DB, unit test |
| **Yovan Budianto T** | 5803025020 | Design Lead | Concept `Verification`, wireframe lo-fi Figma, arah visual `DESIGN.md`, alur KTP/KTM |
| **Zagar Nasrullah** | 5803025048 | Frontend Lead (QA & DevOps) | Concept `Circulation`, antarmuka Next.js, komponen interaktif, responsivitas mobile |

*(Catatan: tanggal tiap minggu ditandai `[Sesuaikan tanggal]` bila perlu diselaraskan dengan jadwal kalender perkuliahan.)*

---

## Minggu 1 — Perumusan Masalah, Nilai (VSD), & Wireframe Lo-Fi
**Periode:** `[Minggu 1 — Sesuaikan tanggal]`

### Pekerjaan Selesai
- **Fino Teguh Y:** Menyusun rumusan masalah, batasan ruang lingkup, pembagian peran/concept tim, dan struktur repository awal (`backend/`, `frontend/`, `docs/`).
- **Bendictus Rendra A.P.P:** Merancang arsitektur backend *Concepts + Syncs* agar setiap domain mandiri tanpa *circular import*, serta menyiapkan konfigurasi awal Go (`go.mod`) dan Docker Compose PostgreSQL.
- **Yovan Budianto T:** Membuat 24 layar wireframe lo-fi di Figma (`Digital-Libary`) mencakup Autentikasi, Anggota, Petugas, dan Admin, serta merumuskan arah visual *Sunlit Folio / Midnight Studio* (`DESIGN.md`).
- **Zagar Nasrullah:** Menyiapkan proyek Next.js App Router + TypeScript + Tailwind CSS v4 beserta layout dasar `AppShell` dan sistem tema terang/gelap.

### Kendala & Solusi
- **Kendala:** Banyaknya alur peran (Pengunjung, Anggota, Petugas, Admin) berpotensi membuat navigasi rumit.
- **Solusi:** Menyepakati pembagian menu per peran sejak tahap wireframe lo-fi dan memisahkan katalog publik agar tetap bisa diakses tanpa login.

---

## Minggu 2 — Data Model (ERD), Kontrak API, & Sirkulasi Inti
**Periode:** `[Minggu 2 — Sesuaikan tanggal]`

### Pekerjaan Selesai
- **Fino Teguh Y:** Membangun concept `Catalog` (`books`, `tags`, `book_tags`), fitur pencarian & filter katalog, serta menyusun dokumentasi `docs/erd.md` dan `docs/openapi.yaml`.
- **Bendictus Rendra A.P.P:** Menulis migrasi SQL `00001_init_schema.sql` sampai `00004_reference_by_id_across_concepts.sql`, membangun `Identity`, `Session` (cookie `HttpOnly` + CSRF), serta pola *dual store* (`pg_store.go` + `memory_store.go`).
- **Yovan Budianto T:** Merancang alur tampilan detail buku, kartu buku (`BookCard`, `BookCover` dengan sampul `2:3`), serta spesifikasi pesan error dan state kosong/loading.
- **Zagar Nasrullah:** Membangun halaman Beranda (`/`), Katalog (`/catalog`), Detail Buku (`/catalog/[id]`), Login/Register, dan integrasi proxy `/api/v1/*` di `next.config.ts`.

### Kendala & Solusi
- **Kendala:** Pengujian backend bergantung pada PostgreSQL lokal sehingga iterasi lambat.
- **Solusi:** Menerapkan `memory_store.go` pada setiap concept sehingga server bisa jalan instan dengan `DATABASE_URL=memory` dan unit test berjalan dalam milidetik.

---

## Minggu 3 — Verifikasi KTP/KTM, Antrean Reservasi 48 Jam, & Meja Petugas
**Periode:** `[Minggu 3 — Sesuaikan tanggal]`

### Pekerjaan Selesai
- **Fino Teguh Y:** Mengintegrasikan alur persetujuan serah terima fisik dan pengembalian buku dengan pembaruan stok katalog (`DecrementAvailable` / `IncrementAvailable`) serta seeder demo (`cmd/seed`).
- **Bendictus Rendra A.P.P:** Membangun concept `Reservation` (antrean FIFO & promosi otomatis saat buku kembali), background worker `ExpireStaleHolds` (tiap 1 menit), serta menulis 8 test di `holds_test.go` dan 4 test di `verification_test.go`.
- **Yovan Budianto T:** Membangun concept `Verification` (migrasi `00005`), validasi NIK KTP 16 digit / NIM KTM, kompresi gambar di browser, tampilan nomor tersamar untuk anggota, dan halaman `/verifications` untuk petugas.
- **Zagar Nasrullah:** Membangun halaman Pinjaman Saya (`/loans`), Reservasi (`/reservations`), Meja Petugas (`/librarian`), Riwayat Sirkulasi (`/history`), serta pencatatan insiden buku rusak/hilang.

### Kendala & Solusi
- **Kendala:** Risiko foto KTP/KTM ter-cache di browser atau bisa diakses pengguna tidak berwenang.
- **Solusi:** Membatasi endpoint `/api/v1/verifications/{id}/document` khusus peran `librarian`/`admin` dan menambahkan header `Cache-Control: no-store`.

---

## Minggu 4 — E-book PDF, Ulasan Terverifikasi, Daftar Bacaan, & Laporan Admin
**Periode:** `[Minggu 4 — Sesuaikan tanggal]`

### Pekerjaan Selesai
- **Fino Teguh Y:** Membangun dukungan e-book (`00006_ebooks.sql`, upload/hapus PDF maks. 15 MB, filter `Ada e-book` di katalog) dan memastikan `DeleteBook` membersihkan seluruh referensi lintas-concept secara aman.
- **Bendictus Rendra A.P.P:** Menerapkan migrasi `00007_public_lists_staff_only.sql` dan `00008_password_resets.sql`, endpoint laporan admin (`/api/v1/reports/summary` & `loans.csv`), serta test di `ebook_review_test.go` dan `readinglist_test.go` (total 15 sync test, coverage 45.8%).
- **Yovan Budianto T:** Menyempurnakan pengalaman baca e-book daring (`/catalog/[id]/baca` berbasis `pdf.js`), halaman Profil (`/profile`), dan alur ganti/reset kata sandi.
- **Zagar Nasrullah:** Membangun halaman Daftar Bacaan (`/lists`, `/lists/[id]`), Kelola Pengguna (`/admin/users`), dan Laporan Perpustakaan (`/admin/reports`) dengan dukungan cetak PDF (`@media print`).

### Kendala & Solusi
- **Kendala:** Upload PDF e-book mendekati 15 MB terpotong oleh batas bawaan proxy Next.js (10 MB).
- **Solusi:** Menaikkan `experimental.proxyClientMaxBodySize` menjadi `"16mb"` di `frontend/next.config.ts`.

---

## Minggu 5 — Peningkatan UI Frontend, Floating Navbar, & Animasi
**Periode:** `[Minggu 5 — Sesuaikan tanggal]`

### Pekerjaan Selesai
- **Fino Teguh Y:** Memverifikasi build produksi (`tsc --noEmit`, `eslint`, `next build --webpack`) dan kesesuaian seluruh fitur dengan pedoman desain `DESIGN.md`.
- **Bendictus Rendra A.P.P:** Memeriksa performa respons API dan stabilitas endpoint `/api/v1/books`, `/api/v1/tags`, serta healthcheck `/healthz`.
- **Yovan Budianto T:** Merancang hiasan visual khas perpustakaan (`BookmarkRibbon`, `ExLibrisStamp`, `FolioDivider`, lipatan sudut halaman `page-fold-corner`, dan kilau sampul buku `cover-sheen`) tanpa mengorbankan kontras WCAG AA.
- **Zagar Nasrullah:** Mengubah navbar menjadi *floating island navbar* dengan *reading progress bar* di `AppShell.tsx`, menambahkan `ScrollReveal`, `BackToTopButton`, indikator durasi etalase rak, serta memastikan dukungan penuh `prefers-reduced-motion: reduce`.

### Kendala & Solusi
- **Kendala:** Peringatan ESLint `react-hooks/set-state-in-effect` pada fallback `ScrollReveal` dan kekhawatiran section tinggi tidak segera muncul pada threshold 10%.
- **Solusi:** Memindahkan fallback ke `requestAnimationFrame` dan menurunkan threshold `IntersectionObserver` menjadi `0.01`.

---

## Minggu 6 — Deployment Cloud, Pembersihan Git, & Dokumentasi Lengkap
**Periode:** `10–12 Desember 2026`

### Pekerjaan Selesai
- **Fino Teguh Y:** Merapikan `.gitignore` dan membersihkan riwayat Git dari folder `.agents/` & cache build (ukuran push turun dari `233,30 MiB` / `HTTP 413` menjadi `6,71 MiB`), men-deploy Frontend ke Vercel, menormalkan trailing slash `API_INTERNAL_URL`, serta mengoordinasikan integrasi akhir repo.
- **Bendictus Rendra A.P.P:** Memverifikasi konfigurasi environment production (`COOKIE_SECURE=true`, `TRUST_PROXY=true`, `FRONTEND_ORIGIN`, `DATABASE_URL`), serta menyusun matriks hak akses lengkap (`docs/permissions.md`) dan diagram arsitektur (`docs/architecture.md`).
- **Yovan Budianto T:** Mengekspor 8 layar utama wireframe lo-fi dari Figma ke `docs/wireframes/` dan melengkapi dokumentasi `docs/part-a.md` serta `docs/part-b.md`.
- **Zagar Nasrullah:** Menguji tampilan live di Vercel (mode terang/gelap, responsivitas mobile, navigasi) serta memperbarui status dokumen dan struktur repo di `README.md`.

### Kendala & Solusi
- **Kendala 1:** Push ke `git-eng.ukwms.ac.id` gagal dengan `HTTP 413 Payload Too Large` karena 2 commit lama masih menyimpan 23.370 objek (`233 MiB`).
- **Solusi 1:** Membuat *orphan branch* bersih dengan 133 file kode sumber (`6,71 MiB`) sehingga push ke `git-eng` dan mirror GitHub berhasil dalam hitungan detik.
- **Kendala 2:** Beberapa penyedia hosting gratis (Render/Hugging Face) membatasi deployment Docker tanpa verifikasi kartu atau paket berbayar; selain itu pada PostgreSQL lokal daftar buku sempat kosong sebelum seeder dijalankan.
- **Solusi 2:** Menyiapkan `backend/Dockerfile` yang portabel agar dapat di-deploy ke penyedia container mana pun dan mendokumentasikan perintah seeder (`cmd/seed`) serta mode `DATABASE_URL=memory`.
