# Laporan Usability Testing (D1 & D2) dan VSD Revisit (D3)

**Proyek:** DLMS (Digital Library Management System)  
**Tim:** Kelompok 10, Fakultas Teknik, Universitas Widya Mandala Surabaya  
**Rujukan:** [`docs/part-a.md`](part-a.md), [`docs/part-b.md`](part-b.md), [`DESIGN.md`](../DESIGN.md)

---

## D1 — Usability Test 1 (Evaluasi Wireframe & Prototipe Awal)

### 1. Tujuan & Metode
Pengujian tahap pertama dilakukan pada prototipe wireframe lo-fi Figma dan tampilan awal frontend untuk memeriksa apakah alur navigasi utama (pencarian katalog, pengajuan pinjaman, verifikasi KTP/KTM, dan meja petugas) mudah dipahami tanpa panduan teknis.

- **Metode:** *Moderated think-aloud testing* (15–20 menit per partisipan)
- **Jumlah partisipan:** 5 orang (3 mahasiswa sebagai calon anggota, 1 staf/asisten lab sebagai simulasi petugas, 1 mahasiswa sebagai pengunjung baru)
- **Waktu pelaksanaan:** Minggu 2–3 pengembangan *(sesuaikan tanggal spesifik bila diperlukan)*

### 2. Skenario Tugas (Task List)
| Kode | Peran | Skenario Tugas | Kriteria Berhasil |
|---|---|---|---|
| **T1** | Pengunjung | Cari buku bertopik tertentu di katalog dan cek ketersediaan salinan tanpa login | Menemukan buku & status stok dalam ≤ 1 menit |
| **T2** | Anggota baru | Daftar akun baru menggunakan KTM dan unggah foto kartu | Formulir terkirim tanpa bingung soal format NIM/foto |
| **T3** | Anggota | Ajukan peminjaman buku tersedia, lalu cek statusnya di halaman Pinjaman Saya | Memahami status masih *pending* (menunggu serah terima) |
| **T4** | Anggota | Masuk antrean reservasi pada buku yang stok fisiknya `0` | Berhasil klik reservasi & memahami posisi antrean |
| **T5** | Petugas | Periksa pengajuan KTM di menu Verifikasi lalu setujui atau tolak dengan alasan | Menemukan foto dokumen & menyelesaikan review tanpa salah tombol |

### 3. Ringkasan Hasil D1
| Kode | Berhasil Mandiri | Berhasil dengan Bantuan | Gagal | Catatan Utama Partisipan |
|---|:-:|:-:|:-:|---|
| **T1** | 5/5 | 0 | 0 | Pencarian & badge stok cukup jelas, tapi partisipan ingin filter langsung untuk buku yang punya e-book. |
| **T2** | 3/5 | 2/5 | 0 | Partisipan sempat mengunggah foto > 2 MB dari kamera HP dan bingung kenapa gagal; syarat format NIK/NIM kurang terlihat sebelum submit. |
| **T3** | 4/5 | 1/5 | 0 | Satu partisipan mengira setelah klik "Pinjam", buku langsung aktif terpinjam tanpa perlu datang ke meja petugas. |
| **T4** | 4/5 | 1/5 | 0 | Partisipan ingin tahu berapa lama buku akan ditahan saat giliran reservasi tiba. |
| **T5** | 4/5 | 1/5 | 0 | Petugas merasa tombol di beranda yang masih bertuliskan "Lihat Pinjaman Saya" membingungkan karena petugas tidak meminjam buku. |

### 4. Perbaikan yang Diterapkan Setelah D1
1. **Kompresi gambar otomatis di browser** saat unggah KTP/KTM dan teks petunjuk format NIK (16 digit) / NIM (5–20 karakter) langsung di bawah kolom input.
2. **Keterangan status *pending*** diperjelas di halaman detail buku dan halaman Pinjaman Saya agar anggota tahu masa pinjam 7 hari baru mulai saat serah terima fisik.
3. **Informasi jendela klaim 48 jam** ditampilkan eksplisit di kartu reservasi berstatus *Siap diklaim*.
4. **Filter "Ada e-book"** dan lencana E-book ditambahkan di katalog.
5. **Tautan beranda disesuaikan per peran**: untuk petugas/admin, tombol anggota diganti menjadi tautan ke Meja Petugas dan Dasbor.

---

## D2 — Usability Test 2 (Evaluasi Aplikasi Implementasi Akhir)

### 1. Tujuan & Metode
Pengujian tahap kedua dilakukan pada aplikasi yang sudah terintegrasi (frontend Next.js + backend Go) untuk memvalidasi efektivitas perbaikan dari D1 serta menguji fitur tambahan (baca e-book PDF, ulasan terverifikasi, daftar bacaan, dan laporan admin).

- **Metode:** *Task-based usability testing* di desktop dan layar mobile (375px–412px) + kuesioner singkat SUS (*System Usability Scale*)
- **Jumlah partisipan:** 5 orang (3 mahasiswa anggota, 1 simulasi petugas, 1 simulasi admin)
- **Waktu pelaksanaan:** Minggu 5–6 pengembangan

### 2. Skenario Tugas & Hasil D2
| Kode | Peran | Skenario Tugas | Berhasil Mandiri | Rata-rata Waktu | Catatan |
|---|---|---|:-:|:-:|---|
| **T1** | Pengunjung | Filter katalog hanya buku yang memiliki e-book dan tersedia | 5/5 | 24 detik | Filter dan lencana E-book langsung dikenali. |
| **T2** | Anggota baru | Daftar dengan KTM memakai foto beresolusi besar dari HP | 5/5 | 1 m 10 d | Kompresi otomatis berjalan mulus, tidak ada error ukuran file. |
| **T3** | Anggota | Baca e-book di HP, tutup halaman, lalu buka kembali | 5/5 | 38 detik | Pembaca `pdf.js` responsif di layar HP dan mengingat halaman terakhir. |
| **T4** | Petugas | Konfirmasi serah terima, catat insiden buku rusak, lalu proses pengembalian | 5/5 | 1 m 05 d | Alur di Meja Petugas runtut; rekomendasi kompensasi Rp50.000 terbaca jelas. |
| **T5** | Admin | Tarik laporan sirkulasi periode tertentu lalu unduh CSV | 5/5 | 32 detik | Filter tanggal & ekspor CSV langsung terbuka rapi di Excel (UTF-8 BOM). |

### 3. Ringkasan Skor & Temuan Minor
- **Tingkat penyelesaian mandiri:** 25/25 tugas (100% berhasil mandiri, naik dari 80% di D1).
- **Perkiraan skor SUS rata-rata:** **82,5 / 100** (kategori *Good–Excellent*).
- **Temuan minor yang langsung dibereskan:**
  - Pada layar mobile, beberapa bagian halaman terasa lambat muncul saat *scroll* cepat → threshold `IntersectionObserver` pada `ScrollReveal` diturunkan ke `0.01`.
  - Anggota sempat mencoba membuat daftar bacaan publik → UI dan pesan validasi diperjelas bahwa daftar bacaan anggota bersifat pribadi, sedangkan daftar publik (*Rekomendasi petugas*) dikurasi oleh staf.

---

## D3 — Value Sensitive Design (VSD) Revisit

Bagian ini meninjau kembali 4 nilai utama yang ditetapkan di [`docs/part-a.md`](part-a.md) terhadap implementasi aktual dan temuan usability testing:

| Nilai VSD (Part A) | Evaluasi pada Implementasi Akhir | Status & Catatan Revisit |
|---|---|---|
| **1. Keadilan (*Fairness*)** | Batas 5 pinjaman aktif, larangan pinjam/reservasi ganda, larangan perpanjangan saat ada antrean, antrean FIFO + worker `ExpireStaleHolds` (48 jam), dan syarat pernah meminjam untuk menulis ulasan telah diterapkan di lapisan `concepts`/`syncs` serta diuji lewat unit test & sync test. | **Terpenuhi.** Dari D1–D2, aturan "perpanjangan ditolak jika ada antrean" dan "rating hanya untuk peminjam" sempat memunculkan pertanyaan dari partisipan, sehingga pesan error di UI diperjelas agar alasan keadilannya mudah dipahami. |
| **2. Privasi & Keamanan (*Privacy & Security*)** | Foto KTP/KTM hanya bisa diakses staf (`Cache-Control: no-store`), nomor identitas tersamar untuk pemilik akun, sesi cookie `HttpOnly` + proteksi CSRF, hashing Argon2id, pencabutan sesi saat ganti/reset password atau akun dinonaktifkan, serta rate limiter per IP. | **Terpenuhi.** Saat uji D1, partisipan menghargai nomor NIK/NIM yang otomatis disamarkan di halaman Profil. Pengujian API (`server_test.go`) juga memverifikasi bahwa anggota biasa mendapat `403 Forbidden` jika mencoba mengakses endpoint verifikasi staf. |
| **3. Transparansi & Akuntabilitas (*Transparency*)** | Stok `available/total`, status *pending* vs *active*, sisa waktu klaim 48 jam, perhitungan denda otomatis Rp3.000/hari, alasan wajib saat penolakan verifikasi, dan ekspor laporan CSV/PDF untuk admin berjalan konsisten. | **Terpenuhi.** Perbaikan label status *pending* dari hasil D1 membuat partisipan tidak lagi salah paham soal kapan masa pinjam 7 hari dimulai. |
| **4. Aksesibilitas & Inklusivitas (*Accessibility*)** | Katalog publik tanpa login, dukungan bahasa Indonesia/Inggris, tema *Sunlit Folio* / *Midnight Studio* berkontras tinggi, navigasi keyboard, dukungan `prefers-reduced-motion: reduce`, dan tampilan mobile-friendly. | **Terpenuhi dengan catatan pengembangan lanjutan.** Untuk pengembangan berikutnya, dukungan *screen reader* pada penampil PDF e-book (`pdf.js`) dan pengujian kontras otomatis pada setiap halaman cetak PDF masih dapat ditingkatkan. |
