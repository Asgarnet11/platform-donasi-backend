# Backend Platform Donasi Global (Go Service)

![Go Version](https://img.shields.io/badge/Go-1.21%2B-blue.svg)
![License](https://img.shields.io/badge/License-MIT-green.svg)

Layanan backend untuk platform donasi global yang berfungsi sebagai agregator multi-payment gateway. Dibangun dengan Go menggunakan prinsip Clean Architecture untuk memastikan kode yang testable, scalable, dan mudah dipelihara.

---

## 🏛️ Arsitektur

Proyek ini menggunakan struktur **Clean Architecture** untuk memisahkan logika bisnis dari detail teknis (database, framework).

- `/cmd`: Titik masuk aplikasi.
- `/internal/domain`: Entitas & struct inti bisnis.
- `/internal/repository`: Kontrak (interface) untuk akses data.
- `/internal/usecase`: Seluruh logika bisnis aplikasi.
- `/internal/handler`: HTTP handler & routing (menggunakan Gin).
- `/internal/config`: Manajemen konfigurasi terpusat.

---

## ✨ Fitur Utama

- **Otentikasi & Manajemen Pengguna:** Registrasi, Login (JWT), Middleware Otentikasi.
- **Manajemen Profil Kreator:** Update profil (nama, deskripsi), upload gambar (via Pre-signed URL).
- **Halaman Publik Kreator:** Endpoint publik untuk menampilkan profil berdasarkan `display_name`.
- **Sistem Wallet & Ledger:** Dompet internal per kreator dengan pencatatan semua transaksi (kredit/debit).
- **Alur Donasi (End-to-End):**
  - Membuat transaksi & menghasilkan payment link dari Xendit.
  - Menangani konfirmasi pembayaran via Webhook yang aman.
  - Mengkreditkan dana ke dompet kreator secara otomatis.
- **Alur Penarikan Dana (Payout):**
  - Membuat permintaan penarikan dana.
  - Mengurangi saldo dari dompet secara transaksional.
- **Keamanan:** Hashing password (BCrypt), validasi input, verifikasi token JWT & Webhook.
- **Konfigurasi Terpusat:** Manajemen env variables yang rapi.
- **Dokumentasi API:** Disediakan melalui Postman Collection dan Swagger UI.

---

## 🚀 Panduan Memulai

### Prasyarat

- Go (versi 1.21+)
- Docker & Docker Compose
- `golang-migrate` (Lihat dokumentasi instalasi)
- Postman (Untuk testing)

### Instalasi & Konfigurasi

1.  **Clone repository ini:**

    ```bash
    git clone [URL_REPO_ANDA]
    cd nama-proyek
    ```

2.  **Buat file konfigurasi `.env`:**
    Salin `.env.example` menjadi `.env` dan isi semua nilainya.

    ```bash
    cp .env.example .env
    ```

3.  **Jalankan Database (PostgreSQL):**

    ```bash
    docker-compose up -d
    ```

4.  **Jalankan Migrasi Database:**
    Pastikan `DATABASE_URL` di `.env` sudah benar atau ganti string koneksi di bawah ini.

    ```bash
    migrate -database "postgres://admin:secret@localhost:5433/donasi_db?sslmode=disable" -path internal/database/migrations up
    ```

5.  **Install Dependensi Go:**

    ```bash
    go mod tidy
    ```

6.  **Jalankan Server:**
    ```bash
    go run ./cmd/server/main.go
    ```
    Server akan berjalan di `http://localhost:8080` (atau port yang didefinisikan di `.env`).

---

## ⚙️ Variabel Environment (.env)

| Variabel                             | Deskripsi                                               | Contoh                                                             |
| ------------------------------------ | ------------------------------------------------------- | ------------------------------------------------------------------ |
| `APP_PORT`                           | Port tempat server Go berjalan.                         | `8080`                                                             |
| `DATABASE_URL`                       | URL koneksi lengkap ke database PostgreSQL.             | `postgres://admin:secret@localhost:5433/donasi_db?sslmode=disable` |
| `JWT_SECRET`                         | Kunci rahasia untuk menandatangani token JWT.           | `kunci-rahasia-yang-sangat-panjang`                                |
| `JWT_EXPIRY_HOURS`                   | Masa berlaku token JWT dalam jam.                       | `72`                                                               |
| `XENDIT_SECRET_KEY`                  | Kunci API Secret dari dashboard Xendit (mode tes).      | `xnd_development_...`                                              |
| `XENDIT_CALLBACK_VERIFICATION_TOKEN` | Token verifikasi untuk mengamankan webhook dari Xendit. | `RAHASIA-WEBHOOK-SAYA-12345`                                       |
| `R2_ENDPOINT`                        | URL endpoint Cloudflare R2.                             | `https://<ACCOUNT_ID>.r2.cloudflarestorage.com`                    |
| `R2_BUCKET_NAME`                     | Nama bucket di R2 untuk menyimpan gambar.               | `platform-donasi-profile-pictures`                                 |
| `R2_ACCESS_KEY_ID`                   | Access Key ID untuk API R2.                             | `...`                                                              |
| `R2_SECRET_ACCESS_KEY`               | Secret Access Key untuk API R2.                         | `...`                                                              |

---

## 📚 Dokumentasi API

Dokumentasi API lengkap tersedia dalam dua format:

1.  **Postman:** Impor file `Platform-Donasi-API.postman_collection.json` ke dalam Postman Anda.
2.  **Swagger UI:** Setelah server berjalan, buka [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html) di browser Anda.
