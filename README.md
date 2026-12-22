# [GS] Game Store — S-Team Lite

Aplikasi marketplace game digital berbasis web. Repository ini berisi source code frontend dan backend. **File dump database dan data pendukung yang bersifat pribadi dibagikan terpisah oleh pemilik repository, bukan melalui GitHub.**

## Teknologi

- **Frontend:** Nuxt 3, Vue 3, Pinia, Tailwind CSS, Bun
- **Backend:** Go 1.26.1+, Gin, GORM, Air
- **Database:** MySQL 8.x
- **Database aktif:** `ecommerce_demo_db` (bukan `ecommerce_db` yang lama)

## Persiapan

Pasang aplikasi berikut di laptop:

1. **Git** — untuk mengambil source code.
2. **Go 1.26.1 atau lebih baru** — untuk backend.
3. **Bun** — untuk frontend dan development launcher.
4. **MySQL 8.x** — bisa menggunakan MySQL dari Laragon.
5. **Air** — untuk menjalankan backend dengan auto-reload.

Pastikan perintah `git`, `go`, `bun`, dan `mysql` bisa dipanggil dari PowerShell atau terminal.

### Instal Air

```bash
go install github.com/air-verse/air@latest
```

Pastikan folder binary Go (biasanya `%USERPROFILE%\go\bin` di Windows) sudah masuk ke `PATH`. Tutup dan buka kembali terminal, lalu periksa:

```bash
air -v
```

## 1. Clone repository

```bash
git clone https://github.com/Bellionnn/S-Team-Lite.git
cd S-Team-Lite
```

## 2. Siapkan database

Bagian ini cukup dilakukan satu kali di laptop masing-masing. Gunakan database **`ecommerce_demo_db`** (aktif), bukan `ecommerce_db` (legacy).

1. Jalankan MySQL dari Laragon atau aplikasi MySQL yang digunakan.
2. Buat database kosong bernama `ecommerce_demo_db`:

   ```sql
   CREATE DATABASE ecommerce_demo_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
   ```

3. Minta **file dump database** kepada pemilik repository melalui jalur pribadi. File tersebut tidak tersedia di GitHub.
4. Impor file dump ke database `ecommerce_demo_db` menggunakan MySQL Workbench (menu **Data Import/Restore**) atau perintah MySQL.

Contoh impor melalui Command Prompt (CMD). Ganti `nama-file-database.sql` dengan nama file dump yang diterima:

```cmd
mysql -u root ecommerce_demo_db < nama-file-database.sql
```

Jika akun MySQL memiliki password, gunakan `-p`:

```cmd
mysql -u root -p ecommerce_demo_db < nama-file-database.sql
```

**Apakah MySQL harus memakai password?** Tidak harus. Jika MySQL lokal di laptop menggunakan akun `root` tanpa password (misalnya konfigurasi Laragon tertentu), gunakan `DB_PASSWORD=` pada file `backend/.env` dan perintah impor tanpa `-p`. Jika MySQL di laptop tersebut memakai password, isi password yang sesuai dan gunakan perintah impor dengan `-p`. Password MySQL adalah pengaturan lokal masing-masing laptop, bukan password yang ditentukan oleh repository.

> **Penting:** gunakan database kosong yang baru dibuat untuk impor. Jangan impor dump ke database yang berisi data penting karena isi tabel dapat tertimpa atau berubah.

### Dump database, migration SQL, AutoMigrate, dan seeder

- **Dump database** adalah salinan database yang berisi struktur tabel dan data. Untuk menyiapkan project, teman yang menerima repository cukup meminta dump database pribadi dari pemilik, lalu mengimpornya.
- **Migration SQL** tersimpan di `backend/internal/database/migrations/` (6 file): `001_create_game_catalog.sql`, `002_add_game_platforms.sql`, `003_create_game_reviews.sql`, `004_add_game_demos.sql`, `005_create_bug_reports.sql`, dan `006_create_voucher_claims.sql`. Katalog game menggunakan migrasi SQL terpisah, bukan AutoMigrate.
- **AutoMigrate** (GORM) hanya dijalankan secara eksplisit saat variabel lingkungan `AUTO_MIGRATE=true`. AutoMigrate berlaku untuk tabel marketplace lama (user, slide, kategori, produk, keranjang, transaksi, voucher, dll.) dan **tidak** untuk model game. Saat startup normal, AutoMigrate dilewati sehingga skema database utama tidak diubah.
- **Seeder** hanya dijalankan secara eksplisit saat variabel lingkungan `RUN_SEEDERS=true`. Seeder menjalankan `SeedData` (akun awal, slide, kategori, produk) dan `SeedGameCatalog` (katalog game, genre, tag). Saat startup normal, seeder dilewati sehingga tidak ada data demo yang ditambahkan.

Jika dump database yang dibagikan sudah lengkap dan sesuai dengan versi project, **jangan jalankan migration SQL atau seeder secara manual lagi**. Jika dump tidak lengkap atau pemilik repository secara khusus meminta migration/seeder dijalankan, ikuti instruksi pemilik agar tidak membuat tabel/kolom ganda atau merusak struktur database.

## 3. Konfigurasi backend

Buat file konfigurasi lokal dengan menyalin contoh:

**PowerShell, dari folder utama project:**

```powershell
Copy-Item .\backend\.env.example .\backend\.env
```

Buka `backend/.env`, lalu sesuaikan konfigurasi MySQL. Contoh untuk MySQL lokal tanpa password:

```env
PORT=8080
DB_USER=root
DB_PASSWORD=
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=ecommerce_demo_db
JWT_SECRET=ganti_dengan_string_acak_yang_panjang_dan_rahasia
FRONTEND_URL=http://localhost:3000
ADMIN_SEED_PASSWORD=
USER_SEED_PASSWORD=
```

Catatan penting:

- `DB_NAME` diisi `ecommerce_demo_db` agar sesuai dengan default kode backend (`internal/config/config.go`). Jika menggunakan nilai bawaan dari `.env.example`, ubah menjadi `ecommerce_demo_db`.
- Jika MySQL menggunakan password, isi nilai `DB_PASSWORD` dengan password MySQL lokal tersebut.
- Ganti `JWT_SECRET` dengan string acak yang panjang (minimal 32 karakter, divisasi oleh kode backend). Jangan memakai contoh secret di atas untuk server publik.
- `ADMIN_SEED_PASSWORD` dan `USER_SEED_PASSWORD` hanya diisi jika Anda ingin menjalankan seeder (`RUN_SEEDERS=true`) untuk membuat akun admin dan member awal. Kosongkan jika tidak diperlukan.

**Jangan membagikan atau mengunggah `backend/.env`.** File itu hanya untuk konfigurasi laptop masing-masing.

## 4. Instal dependency frontend

Dari folder utama project:

```bash
cd frontend
bun install
```

Setelah selesai, kembali ke folder utama:

```bash
cd ..
```

Frontend memakai alamat API default `http://localhost:8080/api`, sehingga file `frontend/.env` tidak wajib dibuat untuk penggunaan lokal standar.

## 5. Jalankan seluruh aplikasi

Setelah MySQL aktif, database `ecommerce_demo_db` diimpor, file `backend/.env` dibuat, dependency frontend dipasang, dan Air tersedia di PATH, jalankan dari **folder utama repository**:

```bash
bun run dev
```

Perintah tersebut menjalankan development launcher (TUI) yang membuka:

- **Backend:** Go Gin + Air, `http://localhost:8080`
- **Frontend:** Nuxt, `http://localhost:3000`

Launcher menampilkan log backend dan frontend dalam satu terminal. Tekan `q` untuk keluar dan mematikan semua server.

Buka aplikasi melalui browser:

```text
http://localhost:3000
```

### Menjalankan server secara terpisah (alternatif)

Jika tidak ingin memakai launcher, buka dua terminal.

Terminal 1 — backend:

```bash
cd backend
go mod download
go run ./cmd/api
```

Backend juga bisa dijalankan dengan Air untuk auto-reload:

```bash
cd backend
air
```

Terminal 2 — frontend:

```bash
cd frontend
bun run dev
```

### Menjalankan dengan AutoMigrate atau seeder (jika diperlukan)

AutoMigrate dan seeder **tidak** berjalan pada startup normal. Aktifkan hanya jika diminta melalui variabel lingkungan, misalnya:

```powershell
# PowerShell (contoh, sesuaikan dengan shell yang digunakan)
$env:AUTO_MIGRATE="true"; $env:RUN_SEEDERS="true"; cd backend; air
```

> Perhatian: hanya aktifkan AutoMigrate/seeder jika pemilik repository secara instruktif memintanya dan Anda telah memahami risiko perubahan skema atau penambahan data pada database `ecommerce_demo_db`.

## 6. Build frontend

Untuk memeriksa build frontend:

```bash
cd frontend
bun run build
```

## Skrip utama (root `package.json`)

| Skrip | Keterangan |
|-------|------------|
| `bun run dev` | Menjalankan launcher TUI (backend + frontend sekaligus) |
| `bun run dev:backend` | Menjalankan backend dengan Air (`cd backend && air`) |
| `bun run dev:frontend` | Menjalankan frontend Nuxt (`cd frontend && bun run dev`) |
| `bun run build` | Build frontend produksi (`cd frontend && bun run build`) |

## Struktur folder utama

```text
S-Team-Lite/
├── backend/
│   ├── cmd/api/                 # Entry point backend (main.go)
│   ├── internal/
│   │   ├── config/              # Konfigurasi & variabel lingkungan
│   │   ├── database/            # Koneksi DB, AutoMigrate, seeder, migrasi SQL
│   │   ├── handlers/            # Handler API
│   │   ├── middleware/          # Middleware (auth, CSRF, rate limiter, dll.)
│   │   └── models/              # Model GORM
│   ├── uploads/                 # File upload lokal
│   ├── .env.example             # Contoh konfigurasi backend
│   └── .air.toml                # Konfigurasi Air (auto-reload)
├── frontend/
│   ├── assets/
│   ├── components/
│   ├── composables/
│   ├── pages/
│   ├── stores/
│   └── nuxt.config.ts
├── scripts/
│   └── dev-tui.ts               # Development launcher TUI
├── package.json                 # Skrip root project
└── README.md
```

## Jika mengalami masalah

- **Backend tidak bisa terhubung ke MySQL:** pastikan MySQL aktif, database `ecommerce_demo_db` sudah dibuat, dan pengaturan `DB_USER`, `DB_PASSWORD`, `DB_HOST`, `DB_PORT`, serta `DB_NAME` di `backend/.env` benar.
- **Tabel atau data tidak ditemukan:** pastikan dump database dari pemilik sudah diimpor dengan benar ke `ecommerce_demo_db`. Jangan menjalankan migration atau seeder tambahan tanpa memastikan dump memang belum memuat struktur tersebut.
- **Perintah `air` tidak ditemukan:** instal Air dan pastikan folder `%USERPROFILE%\go\bin` masuk ke `PATH`, lalu buka terminal baru.
- **Frontend tidak bisa mengakses API:** pastikan backend berjalan di port `8080`.
- **Port 3000 atau 8080 sedang digunakan:** hentikan aplikasi lain yang memakai port tersebut sebelum menjalankan project.
- **Gambar atau file upload tidak muncul:** file upload lokal mungkin perlu dibagikan terpisah oleh pemilik repository jika tidak termasuk dalam dump atau source code.
- **Kesalahan konfigurasi JWT:** `JWT_SECRET` wajib diisi dan minimal 32 karakter sesuai validasi kode backend.

## Keamanan dan pembagian database

- Jangan commit `backend/.env`, password, JWT secret, atau kredensial lainnya.
- Jangan mengunggah dump database, backup, data pengguna, atau file upload privat ke repository publik.
- Minta dump database dan file pendukung yang diperlukan langsung kepada pemilik repository melalui jalur pribadi.
- Setiap orang menggunakan MySQL dan file `.env` milik laptop masing-masing.

---

Project ini dikembangkan untuk keperluan pembelajaran dan tugas.
