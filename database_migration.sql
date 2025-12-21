-- Database Migration Script untuk Sistem Peminjaman Aset Kampus
-- Jalankan script ini di PostgreSQL untuk setup database

-- 1. Buat database (jalankan ini terpisah jika belum ada)
-- CREATE DATABASE peminjaman;
-- \c peminjaman;

-- 2. Buat tabel users
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    username VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    role VARCHAR(50) DEFAULT 'user' CHECK (role IN ('admin', 'user'))
);

-- 3. Buat tabel assets
CREATE TABLE IF NOT EXISTS assets (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    name VARCHAR(255) NOT NULL,
    category VARCHAR(100) NOT NULL,
    total_stock INTEGER NOT NULL DEFAULT 0 CHECK (total_stock >= 0),
    available INTEGER NOT NULL DEFAULT 0 CHECK (available >= 0)
);

-- 4. Buat tabel loans
CREATE TABLE IF NOT EXISTS loans (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    asset_id INTEGER NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    borrow_date TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    return_date TIMESTAMP WITH TIME ZONE NOT NULL,
    actual_return TIMESTAMP WITH TIME ZONE,
    status VARCHAR(50) DEFAULT 'dipinjam' CHECK (status IN ('dipinjam', 'dikembalikan', 'terlambat'))
);

-- 5. Buat tabel notifications
CREATE TABLE IF NOT EXISTS notifications (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    type VARCHAR(50) NOT NULL CHECK (type IN ('overdue', 'reminder', 'system')),
    is_read BOOLEAN DEFAULT FALSE,
    read_at TIMESTAMP WITH TIME ZONE
);

-- 6. Buat indexes untuk performa
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
CREATE INDEX IF NOT EXISTS idx_loans_user_id ON loans(user_id);
CREATE INDEX IF NOT EXISTS idx_loans_asset_id ON loans(asset_id);
CREATE INDEX IF NOT EXISTS idx_loans_status ON loans(status);
CREATE INDEX IF NOT EXISTS idx_notifications_user_id ON notifications(user_id);
CREATE INDEX IF NOT EXISTS idx_notifications_is_read ON notifications(is_read);

-- 7. Insert data awal (admin user)
-- Password: admin123 (hashed dengan bcrypt)
-- Ganti password hash ini dengan hash yang benar dari aplikasi Go
INSERT INTO users (username, password, role) VALUES
('admin', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'admin')
ON CONFLICT (username) DO NOTHING;

-- 8. Insert contoh data assets
INSERT INTO assets (name, category, total_stock, available) VALUES
('Laptop Dell Inspiron', 'Elektronik', 10, 8),
('Proyektor Epson', 'Elektronik', 5, 5),
('Buku Programming', 'Buku', 20, 15),
('Kabel HDMI', 'Aksesoris', 15, 12)
ON CONFLICT DO NOTHING;

-- 9. Buat trigger untuk update updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_assets_updated_at BEFORE UPDATE ON assets FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_loans_updated_at BEFORE UPDATE ON loans FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_notifications_updated_at BEFORE UPDATE ON notifications FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- 10. Buat function untuk cek constraint stock
CREATE OR REPLACE FUNCTION check_asset_stock()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.available > (SELECT total_stock FROM assets WHERE id = NEW.asset_id) THEN
        RAISE EXCEPTION 'Available stock cannot exceed total stock';
    END IF;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER check_asset_stock_trigger BEFORE INSERT OR UPDATE ON assets FOR EACH ROW EXECUTE FUNCTION check_asset_stock();

-- Setup selesai!
-- Untuk menjalankan aplikasi:
-- 1. Pastikan PostgreSQL running
-- 2. Ganti password di config/database.go sesuai password PostgreSQL-mu
-- 3. Jalankan: go run main.go
