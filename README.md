# Stock Aggregator

Stock Aggregator membantu investor saham Indonesia melihat posisi saham dan saldo kas dari beberapa rekening sekuritas dalam satu dashboard. Pengguna memilih broker, menghubungkan Gmail, lalu mengimpor riwayat transaksi dari email konfirmasi perdagangan (*trade confirmation* atau TC).

## Cara kerja

1. Pengguna masuk dan memilih broker. Saat menghubungkan Gmail, aplikasi meminta izin baca dari Google untuk mencari email broker tersebut.
2. Pada konfigurasi awal, backend mencari riwayat email yang cocok dengan broker pilihan. Template di PostgreSQL mengatur pengenalan email dan format dokumen. Jenis transaksi yang didukung berbeda untuk tiap broker. Daftarnya tersedia di halaman broker yang ditautkan dari halaman login.
3. Parser membaca lampiran dan menghasilkan transaksi terstruktur. Untuk format yang sulit dibaca, backend dapat menggunakan fallback sesuai konfigurasi, termasuk Docling untuk tabel Ajaib. Hasil ekstraksi menjalani validasi sebelum disimpan. Dokumen yang masih tertunda dapat dicoba kembali.
4. Backend menyimpan transaksi per pengguna dan broker. Referensi transaksi dan catatan pesan yang telah diproses membantu mencegah duplikasi saat sinkronisasi diulang. Untuk broker yang didukung, impor juga mencatat setoran, penarikan, dan dividen.
5. Dashboard menggabungkan posisi saham, harga pasar dari Yahoo Finance, dan saldo kas untuk menghitung nilai portofolio. Halaman Performance membandingkan catatan nilai antarhari. Setoran dan penarikan ikut memengaruhi perubahan nilai tersebut.

## Stack

| Bagian | Teknologi dan peran |
| --- | --- |
| Frontend | React, TypeScript, Vite, React Router, dan Tailwind CSS untuk dashboard, konfigurasi broker, serta riwayat transaksi |
| Backend | Go, Gin, dan GORM untuk API, autentikasi, sinkronisasi Gmail, dan pemrosesan transaksi |
| Database | PostgreSQL untuk broker, template parser, transaksi, saldo, dan catatan performa |
| Integrasi | Google OAuth dan Gmail API untuk akses email, Yahoo Finance untuk harga saham |
| Infrastruktur lokal | Docker Compose menjalankan PostgreSQL, API Go, dan frontend yang disajikan Nginx |

## Menjalankan secara lokal

Dari direktori utama, salin contoh konfigurasi saat pertama kali menyiapkan proyek.

```sh
cp -n .env.example .env
```

Isi `DB_PASS`, `JWT_SECRET`, dan `ENCRYPTION_KEY` di `.env`. Kunci enkripsi harus tepat 32 byte. Jika memakai database yang sudah berisi token Gmail, gunakan kembali kunci asli database itu. Untuk login Google dan impor Gmail, isi juga kredensial OAuth, aktifkan Gmail API, dan daftarkan URL callback persis seperti nilai `GOOGLE_REDIRECT_URL`.

```sh
docker compose up --build -d
docker compose ps
```

Buka dashboard di <http://localhost:8000>. Status backend tersedia di <http://localhost:8080/health>. Konfigurasi Compose lokal menonaktifkan cron Gmail sehingga sinkronisasi bisa diuji melalui aplikasi. Fallback Docling membutuhkan Python, paket Docling, dan model lokal pada lingkungan backend.

## Publikasi

- **GitHub Pages** menyajikan halaman dokumentasi statis dari branch `main`, folder `/docs`. Halaman tersebut mengarahkan pembaca ke README ini.
- **Vercel** menyajikan frontend. Jika Root Directory menggunakan root repositori, konfigurasi Vercel memilih build statis dari `frontend/package.json`. Jika menggunakan `frontend` sebagai Root Directory, pilih preset **Vite** dan output `dist`. Tetapkan `VITE_ENV=PRODUCTION` dan `VITE_PROD_API_URL` ke URL HTTPS backend sebelum membangun ulang.
- **Backend** dijalankan terpisah dengan PostgreSQL. Sesuaikan origin frontend yang diizinkan API, `FRONTEND_URL`, dan callback Google untuk domain deployment.

## Pengujian

```sh
(cd api && go test ./...)
(cd frontend && npm ci && npm run build)
```

Lihat [dokumentasi API](api/README.md) untuk rincian endpoint dan [konfigurasi Compose](compose.yaml) untuk port serta layanan lokal.

### Snapshot Performance di Render

Terapkan Blueprint dari `render.yaml` pada branch yang dipakai di produksi. Atur `DB_URL` pada cron job `portfolio-snapshot` ke database backend yang sudah dimigrasikan. Jika memakai internal database URL Render, pilih region yang sama dengan database. Periksa biaya cron job yang ditampilkan Render sebelum mengaktifkan layanan.

Render menjalankan perintah terpisah dari web API pada Senin–Jumat pukul **18.30 dan 23.30 WITA** (10.30 dan 15.30 UTC). Pencatatan pertama menyimpan nilai setelah penutupan. Pencatatan kedua membaca ulang posisi dan kas untuk memasukkan transaksi yang sudah masuk sejak sore. Job melewati hari libur di kalender bursa aplikasi. Pengulangan memperbarui snapshot tanggal yang sama dalam satu transaksi database.

Periksa **Logs** pada layanan cron untuk baris `Snapshot portofolio tersimpan` beserta tanggal dan jumlah broker. Jika kedua eksekusi gagal, gunakan **Trigger Run** setelah penutupan dan sebelum tengah malam WITA pada hari bursa yang sama. Job memakai posisi saat dijalankan dan tidak mengisi ulang tanggal lampau.
