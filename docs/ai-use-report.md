# Part E: AI Use Report

**Proyek:** DLMS (Digital Library Management System)  
**Tim:** Kelompok 10, Fakultas Teknik, Universitas Widya Mandala Surabaya  
**Log Rinci:** [`docs/ai-log.md`](ai-log.md)

---

## 1. Ringkasan Peran AI dalam Proyek

Selama pengerjaan DLMS, tim menggunakan alat bantu AI (**GitHub Copilot**, **ChatGPT**, dan **Antigravity**) secara terbatas sebagai **asisten pengembangan**—terutama untuk mempercepat pekerjaan repetitif (*boilerplate*), mencari penyebab bug spesifik, dan menyusun kerangka awal unit test.

Seluruh keputusan inti proyek tetap dirancang, ditulis, ditinjau, dan diuji oleh anggota tim:

| Area Pekerjaan | Peran Tim (Manusia) | Peran AI (Asisten) | Estimasi Proporsi (Tim : AI) |
|---|---|---|:-:|
| **Perumusan masalah, VSD (Part A), & aturan bisnis** | Analisis masalah perpustakaan kampus, penetapan 4 nilai VSD, denda Rp3.000/hari, batas 5 pinjaman, hold 48 jam, dan aturan verifikasi KTP/KTM. | Tidak menentukan kebijakan; hanya membantu merapikan tata bahasa dokumen. | **90% : 10%** |
| **Desain UI/UX & Wireframe Figma (Part B)** | Pembuatan 24 layar wireframe lo-fi di Figma, arah visual *Sunlit Folio / Midnight Studio*, dan pengujian usability ke partisipan. | Saran minor untuk kelas Tailwind/CSS print & aksesibilitas `prefers-reduced-motion`. | **85% : 15%** |
| **Arsitektur & Kode Backend Go** | Perancangan pemisahan 9 concept + syncs, implementasi aturan sirkulasi/reservasi/verifikasi/e-book, migrasi DB, dan validasi keamanan. | Bantuan referensi sintaks `pgx/v5`, regex validasi NIK, dan debugging error kompilasi/SQL. | **70% : 30%** |
| **Kode Frontend Next.js** | Penyusunan halaman per peran, alur state, komponen interaktif, pembaca `pdf.js`, serta pengujian responsivitas mobile. | Autocomplete tipe TypeScript, contoh konfigurasi `next.config.ts`, dan perbaikan warning ESLint. | **70% : 30%** |
| **Testing & Dokumentasi Teknis** | Penentuan skenario uji, eksekusi `go test` / `npm run build`, serta verifikasi live deployment. | Pembuatan kerangka awal `openapi.yaml` dan scaffolding `*_test.go` untuk 9 concept & HTTP handler. | **55% : 45%** |

Secara keseluruhan, kontribusi pengerjaan berada di kisaran **~70% pekerjaan & verifikasi tim** dan **~30% bantuan AI** pada *boilerplate*, debugging, dan scaffolding test.

---

## 2. Contoh Kasus Ketika Saran AI Dikoreksi atau Ditolak Tim

Tim tidak menerima keluaran AI mentah-mentah. Beberapa contoh koreksi nyata selama pengerjaan:

1. **Penyimpanan sesi menggunakan `localStorage` + JWT (Ditolak):**
   Pada awal pengerjaan autentikasi, AI sempat menyarankan penyimpanan JWT di `localStorage`. Tim menolak pendekatan ini karena rawan XSS dan tidak mendukung pencabutan sesi instan saat ganti password atau penonaktifan akun. Tim memilih **session token di database + cookie `HttpOnly` + CSRF token**.
2. **Akses langsung frontend ke API backend lintas-origin (Dikoreksi):**
   Saran awal untuk memanggil backend langsung dari browser menimbulkan kerumitan cookie lintas-domain (*cross-site cookie*). Tim tetap mempertahankan pola **proxy `/api/v1/*` lewat Next.js (`API_INTERNAL_URL`)** agar browser berkomunikasi dalam satu origin.
3. **Saran memindahkan backend Go ke Vercel Serverless (Ditolak):**
   Saat membahas deployment, tim mengevaluasi opsi menjalankan backend Go langsung di Vercel. Setelah memeriksa keterbatasan Vercel Serverless (tidak mendukung background worker `ExpireStaleHolds` per menit dan batas payload 4,5 MB yang bentrok dengan upload e-book PDF 15 MB), tim memutuskan tetap memisahkan deployment backend berbasis `Dockerfile` dari frontend Vercel.
4. **Penyesuaian kasus uji otomatis (`*_test.go`):**
   Beberapa kerangka test awal yang dihasilkan AI tidak mencerminkan aturan spesifik DLMS (misalnya syarat gambar KTP minimal 300px, batas kompensasi, dan perilaku *rebalance* antrean reservasi), sehingga tim menyesuaikan sendiri payload uji dan memverifikasi hasilnya lewat `go test -v`.

---

## 3. Prinsip Keamanan & Etika Penggunaan AI

- **Tidak ada kredensial/secret asli yang dikirim ke AI:** password database production, token akses Git, dan data pribadi asli tidak pernah dimasukkan ke prompt. Data identitas pada demo/test seluruhnya memakai data fiktif dan gambar sintetis.
- **Pemahaman kode oleh pemilik concept:** setiap anggota bertanggung jawab penuh terhadap concept yang dipegangnya (Fino: `Catalog`, Rendra: `Reservation`, Yovan: `Verification`, Zagar: `Circulation`) dan wajib memahami setiap baris kode yang di-commit.
- **Verifikasi wajib sebelum merge/push:** setiap perubahan yang dibantu AI harus lulus `go test ./...`, `npm run lint`, `npx tsc --noEmit`, dan `npm run build`.

---

## 4. Refleksi & Pelajaran Tim

- **AI paling membantu pada hal yang terdefinisi jelas:** misalnya mencari penyebab error konfigurasi (`proxyClientMaxBodySize` Next.js, error `HTTP 413` Git) dan menulis kerangka unit test yang repetitif.
- **AI tidak bisa menggantikan pemahaman domain & pengujian nyata:** keputusan trade-off VSD, kejelasan alur untuk pengguna kampus, dan pengecekan tampilan langsung di HP tetap harus dilakukan oleh tim melalui usability testing dan review manual.
