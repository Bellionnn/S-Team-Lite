# [GS] Game Store — S-Team Lite

Aplikasi marketplace game digital berbasis web. Repository ini berisi source code frontend dan backend. **File dump database dan data pendukung yang bersifat pribadi dibagikan terpisah oleh pemilik repository, bukan melalui GitHub.**

## Teknologi

- **Frontend:** Nuxt 3, Vue 3, Pinia, Tailwind CSS, Bun
- **Backend:** Go 1.26.1+, Gin, GORM, Air
- **Database:** MySQL 8.x

## Persiapan

Pasang aplikasi berikut di laptop:

1. **Git** — untuk mengambil source code.
2. **Go 1.26.1 atau lebih baru** — untuk backend.
3. **Bun** — untuk frontend dan menjalankan development launcher.
4. **MySQL 8.x** — bisa menggunakan MySQL dari Laragon.
5. **Air** — untuk menjalankan backend dengan auto-reload melalui `bun run dev`.

Pastikan perintah `git`, `go`, `bun`, dan `mysql` bisa dipanggil dari PowerShell atau terminal.

### Instal Air

Jalankan:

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

Bagian ini cukup dilakukan satu kali di laptop masing-masing.

1. Jalankan MySQL dari Laragon atau aplikasi MySQL yang digunakan.
2. Buat database kosong bernama `ecommerce_db`.
3. Minta **file dump database** kepada pemilik repository melalui jalur pribadi. File tersebut tidak tersedia di GitHub.
4. Impor file dump ke database `ecommerce_db` menggunakan MySQL Workbench (menu **Data Import/Restore**) atau perintah MySQL.

Membuat database melalui MySQL:

```sql
CREATE DATABASE ecommerce_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

Contoh impor melalui Command Prompt (CMD). Ganti `nama-file-database.sql` dengan nama file dump yang diterima:

```cmd
mysql -u root ecommerce_db < nama-file-database.sql
```

Jika akun MySQL memiliki password, gunakan `-p` agar MySQL meminta password:

```cmd
mysql -u root -p ecommerce_db < nama-file-database.sql
```

**Apakah MySQL harus memakai password?** Tidak harus. Jika MySQL lokal di laptop menggunakan akun `root` tanpa password (misalnya konfigurasi Laragon tertentu), gunakan `DB_PASSWORD=` pada file `backend/.env` dan perintah impor tanpa `-p`. Jika MySQL di laptop tersebut memakai password, isi password yang sesuai dan gunakan perintah impor dengan `-p`. Password MySQL adalah pengaturan lokal masing-masing laptop, bukan password yang ditentukan oleh repository.

> **Penting:** gunakan database kosong yang baru dibuat untuk impor. Jangan impor dump ke database yang berisi data penting karena isi tabel dapat tertimpa atau berubah.

### Dump database dan migration: apa bedanya?

- **Dump database** adalah salinan database yang berisi struktur tabel dan data di dalamnya. Untuk menyiapkan project, teman yang menerima repository cukup meminta dump database pribadi dari pemilik, lalu mengimpornya.
- **Migration** adalah file instruksi SQL untuk membuat atau mengubah struktur tabel. Repository menyimpan tiga migration katalog game di `backend/internal/database/migrations/`.

File migration yang tersedia:

- `001_create_game_catalog.sql`
- `002_add_game_platforms.sql`
- `003_create_game_reviews.sql`

Backend **tidak menjalankan tiga migration katalog tersebut secara otomatis**. Backend menjalankan `AutoMigrate` untuk beberapa tabel marketplace lama dan seeder ketika mulai berjalan.

Jika dump database yang dibagikan sudah lengkap dan sesuai dengan versi project, **jangan jalankan migration SQL secara manual lagi**. Jika dump tidak lengkap atau pemilik repository secara khusus meminta migration dijalankan, ikuti instruksi pemilik agar tidak membuat tabel/kolom ganda atau merusak struktur database.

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
DB_NAME=ecommerce_db
JWT_SECRET=ganti_dengan_string_acak_yang_panjang_dan_rahasia
FRONTEND_URL=http://localhost:3000
ADMIN_SEED_PASSWORD=
USER_SEED_PASSWORD=
```

Jika MySQL menggunakan password, isi nilai `DB_PASSWORD` dengan password MySQL lokal tersebut. Ganti juga `JWT_SECRET` dengan string acak yang panjang. Jangan memakai contoh secret di atas untuk server publik.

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

Setelah MySQL aktif, database diimpor, file `backend/.env` dibuat, dependency frontend dipasang, dan Air tersedia di PATH, jalankan dari **folder utama repository**:

```bash
bun run dev
```

Perintah tersebut menjalankan development launcher yang membuka:

- **Backend:** Go Gin + Air, `http://localhost:8080`
- **Frontend:** Nuxt, `http://localhost:3000`

Launcher menampilkan log backend dan frontend dalam satu terminal. Gunakan tombol bantuan yang ditampilkan launcher untuk melihat tombol pintas; `q` digunakan untuk keluar.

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

Terminal 2 — frontend:

```bash
cd frontend
bun run dev
```

## 6. Build frontend

Untuk memeriksa build frontend:

```bash
cd frontend
bun run build
```

## Struktur folder utama

```text
S-Team-Lite/
├── backend/
│   ├── cmd/api/                 # Entry point backend
│   ├── internal/                # Config, database, handlers, models, dll.
│   ├── uploads/                 # File upload lokal
│   └── .env.example             # Contoh konfigurasi backend
├── frontend/
│   ├── assets/
│   ├── components/
│   ├── composables/
│   ├── pages/
│   ├── stores/
│   └── nuxt.config.ts
├── scripts/                     # Development launcher
└── README.md
```

## Jika mengalami masalah

- **Backend tidak bisa terhubung ke MySQL:** pastikan MySQL aktif, database `ecommerce_db` sudah dibuat, dan pengaturan `DB_USER`, `DB_PASSWORD`, `DB_HOST`, `DB_PORT`, serta `DB_NAME` di `backend/.env` benar.
- **Tabel atau data tidak ditemukan:** pastikan dump database dari pemilik sudah diimpor dengan benar. Jangan menjalankan migration tambahan tanpa memastikan dump memang belum memuat struktur tersebut.
- **Perintah `air` tidak ditemukan:** instal Air dan pastikan folder `%USERPROFILE%\go\bin` masuk ke `PATH`, lalu buka terminal baru.
- **Frontend tidak bisa mengakses API:** pastikan backend berjalan di port `8080`.
- **Port 3000 atau 8080 sedang digunakan:** hentikan aplikasi lain yang memakai port tersebut sebelum menjalankan project.
- **Gambar atau file upload tidak muncul:** file upload lokal mungkin perlu dibagikan terpisah oleh pemilik repository jika tidak termasuk dalam dump atau source code.

## Keamanan dan pembagian database

- Jangan commit `backend/.env`, password, JWT secret, atau kredensial lainnya.
- Jangan mengunggah dump database, backup, data pengguna, atau file upload privat ke repository publik.
- Minta dump database dan file pendukung yang diperlukan langsung kepada pemilik repository melalui jalur pribadi.
- Setiap orang menggunakan MySQL dan file `.env` milik laptop masing-masing.

---

Project ini dikembangkan untuk keperluan pembelajaran dan tugas.
