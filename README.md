# Sistem Peminjaman Aset Kampus

Sistem web untuk manajemen peminjaman aset kampus dengan fitur autentikasi berbasis role (admin/user).

## Fitur Utama

- ✅ Registrasi akun baru
- ✅ Login dengan JWT authentication
- ✅ Dashboard peminjaman aset (user)
- ✅ Dashboard admin dengan manajemen aset
- ✅ Sistem peminjaman dan pengembalian aset
- ✅ History peminjaman per user
- ✅ Notifikasi overdue dan reminder
- ✅ Role-based access control

## Setup Database PostgreSQL

### 1. Install PostgreSQL
```bash
# Ubuntu/Debian
sudo apt update
sudo apt install postgresql postgresql-contrib

# Windows: Download dari https://www.postgresql.org/download/
```

### 2. Setup Database
```bash
# Login ke PostgreSQL sebagai superuser
sudo -u postgres psql

# Buat database
CREATE DATABASE peminjaman;
\c peminjaman;

# Jalankan migration script
\i database_migration.sql

# Keluar dari psql
\q
```

### Atau gunakan script otomatis:
```bash
# Pastikan PostgreSQL service running
sudo systemctl start postgresql

# Jalankan migration
psql -U postgres -d peminjaman -f database_migration.sql
```

## Konfigurasi Aplikasi

### 1. Edit config/database.go
Ganti password PostgreSQL sesuai setup-mu:
```go
dsn := "host=localhost user=postgres password=TU_PASSWORD_DISINI dbname=peminjaman port=5432 sslmode=disable TimeZone=Asia/Jakarta"
```

### 2. Install Dependencies
```bash
go mod tidy
```

### 3. Jalankan Aplikasi
```bash
go run main.go
```

Aplikasi akan berjalan di: http://localhost:8081

## Flow Aplikasi

1. **Registrasi**: Halaman pertama yang terbuka (`/`)
2. **Login**: Setelah register, user login
3. **Dashboard**:
   - User biasa → `/dashboard` (halaman peminjaman)
   - Admin → `/admin/dashboard` (halaman manajemen)

## Akun Default

- **Admin**: username: `admin`, password: `admin123`
- **User**: Buat akun baru melalui halaman register

## API Endpoints

### Public Routes
- `GET /` → Redirect ke `/register`
- `GET /register` → Halaman registrasi
- `POST /register` → API registrasi
- `GET /login` → Halaman login
- `POST /login` → API login

### Protected Routes (Butuh Auth)
- `GET /dashboard` → Dashboard user
- `GET /my-loans` → History peminjaman
- `GET /api/assets` → List aset
- `POST /api/borrow` → Pinjam aset
- `POST /api/return/:id` → Kembalikan aset

### Admin Routes (Butuh Auth + Admin Role)
- `GET /admin/dashboard` → Dashboard admin
- `POST /admin/assets` → Tambah aset
- `PUT /admin/assets/:id` → Update aset
- `DELETE /admin/assets/:id` → Hapus aset
- `GET /admin/loans` → List semua peminjaman
- `GET /admin/users` → List semua user

## Teknologi

- **Backend**: Go + Gin Framework
- **Database**: PostgreSQL + GORM
- **Authentication**: JWT
- **Frontend**: HTML + JavaScript (vanilla)
- **Password Hashing**: bcrypt

## Troubleshooting

### Error: "Gagal koneksi ke database PostgreSQL"
- Pastikan PostgreSQL service running: `sudo systemctl status postgresql`
- Cek password di `config/database.go`
- Cek apakah database `peminjaman` sudah dibuat

### Error: "pq: role 'postgres' does not exist"
- Gunakan username PostgreSQL yang benar (biasanya `postgres` atau username sistem)

### Admin tidak bisa akses dashboard
- Pastikan role di database adalah `admin` (bukan `administrator`)
- Cek JWT token expired (berlaku 24 jam)
