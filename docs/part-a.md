# Part A: Problem and Values

**Proyek:** DLMS (Digital Library Management System)  
**Tim:** Kelompok 10, Fakultas Teknik, Universitas Widya Mandala Surabaya

---

## 1. Latar Belakang & Rumusan Masalah

Pengelolaan sirkulasi buku fisik di perpustakaan kampus sering menghadapi sejumlah hambatan operasional yang dirasakan baik oleh pembaca (mahasiswa/dosen) maupun petugas perpustakaan:

1. **Ketidakpastian ketersediaan buku di rak**  
   Pembaca harus datang langsung ke perpustakaan hanya untuk memastikan apakah buku referensi yang dicari masih tersedia atau sedang dipinjam seluruhnya.
2. **Antrean buku populer yang tidak transparan**  
   Saat semua salinan sebuah buku sedang dipinjam, pembaca tidak tahu kapan buku kembali atau di urutan ke berapa mereka menunggu. Akibatnya, buku yang baru dikembalikan sering langsung dipinjam oleh pengunjung yang kebetulan datang lebih dulu, bukan yang sudah lama menunggu.
3. **Pencatatan serah terima, jatuh tempo, dan denda yang rawan keliru**  
   Tanpa alur sirkulasi terstruktur, batas waktu pinjam (7 hari), hak perpanjangan (+7 hari), perhitungan denda keterlambatan (Rp3.000/hari), serta pencatatan insiden buku rusak atau hilang sulit diaudit secara konsisten.
4. **Risiko akun fiktif dan hilangnya koleksi fisik**  
   Pendaftaran akun tanpa verifikasi identitas resmi membuka celah peminjaman oleh akun ganda atau pengguna yang tidak dapat dipertanggungjawabkan ketika buku hilang atau rusak.
5. **Keterbatasan akses saat salinan fisik habis**  
   Untuk buku referensi kuliah yang memiliki versi digital (PDF), pembaca membutuhkan cara baca daring yang aman tanpa harus menunggu salinan fisik tersedia.

### Rumusan Masalah
> Bagaimana merancang sistem perpustakaan digital yang membuat pencarian koleksi, peminjaman buku fisik, antrean reservasi, dan akses e-book berjalan **adil, transparan, aman secara privasi, dan mudah diaudit** bagi anggota, petugas, maupun administrator?

---

## 2. Tujuan & Batasan Ruang Lingkup

### Tujuan (Goals)
- Menyediakan katalog publik yang dapat dicari tanpa login (judul, penulis, ISBN, nomor panggil, topik, ketersediaan salinan, dan ketersediaan e-book).
- Mengatur siklus hidup peminjaman buku fisik secara jelas: pengajuan daring (*pending*), konfirmasi serah terima fisik di meja petugas (awal masa pinjam 7 hari), perpanjangan mandiri 1 kali (+7 hari), pengembalian, serta pencatatan insiden rusak/hilang.
- Menjalankan antrean reservasi otomatis yang adil (FIFO) dengan jendela klaim 48 jam begitu salinan kembali ke meja petugas.
- Melindungi koleksi dan akun melalui verifikasi KTP/KTM satu kali per nomor identitas.
- Menyediakan laporan sirkulasi (ekspor CSV dan cetak PDF) bagi administrator untuk evaluasi koleksi.

### Batasan (Non-Goals)
- **Bukan toko buku atau payment gateway daring:** pembayaran denda keterlambatan dan kompensasi buku rusak/hilang dicatat status pelunasannya di meja petugas, tidak memproses transaksi kartu kredit/e-wallet otomatis.
- **Bukan sistem pengantaran logistik:** pengambilan dan pengembalian buku fisik tetap berlangsung tatap muka di meja sirkulasi.
- **Bukan sistem DRM komersial penuh:** pembaca e-book memakai penampil PDF daring di browser khusus anggota terverifikasi dan staf, bukan distribusi file mentah ke publik.

---

## 3. Pemangku Kepentingan (Stakeholders)

### Pemangku Kepentingan Langsung (Direct Stakeholders)

| Stakeholder | Peran Utama | Kebutuhan Utama |
|---|---|---|
| **Pengunjung Publik (Guest)** | Menjelajah katalog sebelum mendaftar | Memeriksa stok buku, detail edisi, dan ulasan tanpa dipaksa login terlebih dahulu |
| **Anggota Pembaca (Member)** | Mahasiswa/dosen peminjam buku | Mengajukan pinjaman, memantau jatuh tempo, memperpanjang pinjaman, antre reservasi secara adil, membaca e-book, menulis ulasan, dan menyusun daftar bacaan pribadi |
| **Petugas Perpustakaan (Librarian)** | Operator meja sirkulasi harian | Memverifikasi KTP/KTM anggota baru, menyetujui/menolak serah terima fisik, memproses pengembalian & denda, mencatat insiden buku rusak/hilang, mengelola katalog/e-book, dan mengurasi daftar bacaan publik |
| **Administrator Sistem (Admin)** | Pengelola tata kelola & audit | Mengatur peran akun (`member`/`librarian`/`admin`), menonaktifkan akun bermasalah beserta pencabutan sesi aktif, serta menarik laporan sirkulasi (CSV/PDF) |

### Pemangku Kepentingan Tidak Langsung (Indirect Stakeholders)

| Stakeholder | Kepentingan | Dampak Sistem |
|---|---|---|
| **Pimpinan Fakultas / Pengelola Perpustakaan** | Akuntabilitas aset buku & efektivitas pengadaan koleksi | Mendapat data objektif dari laporan sirkulasi mengenai buku populer, keterlambatan, dan insiden kehilangan |
| **Pembaca Berikutnya di Antrean** | Kesempatan yang setara untuk meminjam buku referensi | Terlindungi oleh aturan batas 5 pinjaman aktif, larangan perpanjangan saat ada antrean, dan promosi antrean otomatis 48 jam |
| **Penulis & Penerbit (untuk E-book)** | Pengendalian distribusi konten digital | Akses baca e-book dibatasi hanya untuk anggota yang identitasnya terverifikasi dan staf perpustakaan |

---

## 4. Value Sensitive Design (VSD)

Pengembangan DLMS berpegang pada empat nilai utama yang diterjemahkan langsung ke aturan bisnis dan arsitektur sistem:

### 4.1 Nilai Utama & Implementasi Nyata

| Nilai | Makna dalam Konteks DLMS | Implementasi di Sistem |
|---|---|---|
| **Keadilan (*Fairness*)** | Setiap anggota mendapat peluang akses yang setara terhadap koleksi terbatas | Kuota maks. 5 pinjaman aktif; larangan pinjam/reservasi ganda pada judul yang sama (`00003`); perpanjangan +7 hari otomatis ditolak jika ada anggota lain mengantre; antrean reservasi FIFO otomatis dengan batas klaim 48 jam (`ExpireStaleHolds`); ulasan & rating hanya boleh dari anggota yang benar-benar pernah meminjam buku tersebut |
| **Privasi & Keamanan (*Privacy & Security*)** | Data identitas pribadi dilindungi dan tidak diekspos melebihi kebutuhan verifikasi | Foto KTP/KTM hanya bisa diakses peran `librarian`/`admin` dengan header `Cache-Control: no-store`; nomor identitas ditampilkan tersamar untuk pemilik akun; password di-hash dengan `bcrypt`; sesi menggunakan cookie `HttpOnly` + token CSRF; ganti password atau penonaktifan akun otomatis mencabut seluruh sesi aktif; rate limiting per IP |
| **Transparansi & Akuntabilitas (*Transparency*)** | Pengguna mengetahui status, aturan, dan alasan keputusan sistem secara terbuka | Tampilan stok langsung (`available_copies/total_copies`); nomor urut antrean dan sisa waktu klaim 48 jam; denda Rp3.000/hari terhitung otomatis; petugas wajib mengisi alasan saat menolak verifikasi identitas; semua pemeriksaan hak akses ditegakkan di API backend, bukan sekadar menyembunyikan tombol di UI |
| **Aksesibilitas & Inklusivitas (*Accessibility*)** | Sistem nyaman dipakai berbagai perangkat, preferensi visual, dan kemampuan pengguna | Katalog terbuka tanpa login; dukungan dwibahasa (Indonesia/Inggris); tema terang (*Sunlit Folio*) dan gelap (*Midnight Studio*) dengan kontras WCAG AA; navigasi keyboard penuh (`Tab`, `Escape`, indikator fokus jelas); dukungan `prefers-reduced-motion`; target sentuh minimal 44px untuk layar HP |

### 4.2 Ketegangan Nilai (*Value Tensions*) dan Trade-off Desain

Dalam perancangan sistem nyata, beberapa nilai saling berbenturan. Berikut cara DLMS menyeimbangkannya:

| Ketegangan Nilai | Dilema | Keputusan Desain di DLMS |
|---|---|---|
| **Kemudahan Akses vs. Akuntabilitas Aset** | Mewajibkan verifikasi KTP/KTM sejak awal membuat pendaftaran lebih panjang, tetapi tanpa verifikasi buku fisik rawan hilang oleh akun fiktif | Katalog tetap terbuka tanpa login, dan akun baru langsung bisa login & menjelajah. Verifikasi KTP/KTM hanya membatasi aksi berisiko tinggi (pinjam fisik, reservasi, dan baca e-book) lewat sync `Verification` |
| **Fleksibilitas Peminjam vs. Keadilan Antrean** | Peminjam butuh waktu ekstra untuk menyelesaikan buku, tetapi pembaca di antrean menunggu giliran | Perpanjangan mandiri 1 kali (+7 hari) diizinkan **hanya** jika tidak ada anggota lain yang sedang mengantre buku tersebut |
| **Privasi Data Identitas vs. Kebutuhan Audit Petugas** | Foto KTP/KTM bersifat sensitif, namun petugas harus memeriksanya untuk mencegah pemalsuan | Foto dikompres di browser, dicek jenis filenya dari isi biner di server, hanya bisa dibuka oleh `librarian`/`admin` dengan `Cache-Control: no-store`, dan satu nomor identitas tidak boleh dipakai dua akun |
| **Kebebasan Berbagi vs. Kualitas Kurasi Publik** | Daftar bacaan publik bermanfaat bagi mahasiswa, tetapi daftar publik bebas dari semua anggota rawan berisi spam | Anggota bebas membuat daftar bacaan pribadi dengan catatan belajar; daftar bacaan publik (*Rekomendasi petugas*) dibatasi khusus untuk petugas dan admin (migrasi `00007`) |

---

## 5. Potensi Risiko Penyalahgunaan & Mitigasi

| Risiko Penyalahgunaan | Dampak | Mitigasi yang Diterapkan |
|---|---|---|
| **Penimbunan buku oleh satu akun atau akun ganda** | Mahasiswa lain kehabisan buku referensi kuliah | Batas maksimal 5 pinjaman aktif, constraint anti-pinjaman ganda per judul, serta keunikan nomor KTP/KTM per akun |
| **Manipulasi rating/ulasan (*review bombing*)** | Rekomendasi katalog menjadi tidak akurat | Sync `SubmitReview` memverifikasi bahwa pengguna adalah anggota yang pernah memiliki pinjaman sah (bukan *pending* dan bukan akun staf) |
| **Serangan *brute-force* pada login & reset password** | Pengambilalihan akun anggota atau staf | Rate limiter khusus autentikasi (`20 req/menit` per IP), token reset password sekali pakai, dan pencabutan seluruh sesi saat password berubah |
| **Penghapusan data buku yang masih dipinjam** | Riwayat sirkulasi dan pelacakan aset fisik rusak | Sync `DeleteBook` menolak penghapusan jika masih ada salinan di luar rak, membersihkan referensi antrean/ulasan/daftar bacaan secara terkontrol, dan tetap mempertahankan arsip riwayat pinjaman |
| **Penyalahgunaan privilese dari sisi klien** | Pengguna biasa mencoba memanggil endpoint petugas/admin secara langsung | Middleware `requireRoles` di server Go memvalidasi peran dari sesi server pada setiap endpoint sensitif |
