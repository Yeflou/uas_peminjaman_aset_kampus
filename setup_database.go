package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

func main() {
	// Database connection parameters
	host := "localhost"
	port := "5432"
	user := "postgres"
	password := "123"
	dbname := "postgres" // Connect to default postgres database first

	// Connection string for postgres database
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	// Connect to postgres database
	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal("Failed to connect to postgres database:", err)
	}
	defer db.Close()

	// Test connection
	err = db.Ping()
	if err != nil {
		log.Fatal("Failed to ping postgres database:", err)
	}

	fmt.Println("✅ Connected to PostgreSQL successfully!")

	// Check if peminjaman database exists
	var exists bool
	err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = 'peminjaman')").Scan(&exists)
	if err != nil {
		log.Fatal("Failed to check database existence:", err)
	}

	if !exists {
		// Create peminjaman database
		_, err = db.Exec("CREATE DATABASE peminjaman")
		if err != nil {
			log.Fatal("Failed to create peminjaman database:", err)
		}
		fmt.Println("✅ Database 'peminjaman' created successfully!")
	} else {
		fmt.Println("ℹ️  Database 'peminjaman' already exists")
	}

	// Now connect to peminjaman database to create tables
	dbname = "peminjaman"
	psqlInfo = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal("Failed to connect to peminjaman database:", err)
	}
	defer db.Close()

	// Test connection to peminjaman database
	err = db.Ping()
	if err != nil {
		log.Fatal("Failed to ping peminjaman database:", err)
	}

	fmt.Println("✅ Connected to 'peminjaman' database successfully!")

	// Create tables
	createTables(db)

	fmt.Println("🎉 Database setup completed successfully!")
	fmt.Println("You can now run your Go application with: go run main.go")
}

func createTables(db *sql.DB) {
	// Drop existing tables in correct order (due to foreign keys)
	dropSQL := `
DROP TABLE IF EXISTS notifications CASCADE;
DROP TABLE IF EXISTS loans CASCADE;
DROP TABLE IF EXISTS assets CASCADE;
DROP TABLE IF EXISTS users CASCADE;
`
	_, err := db.Exec(dropSQL)
	if err != nil {
		log.Fatal("Failed to drop existing tables:", err)
	}
	fmt.Println("✅ Dropped existing tables")

	// Create tables in correct order
	migrationSQL := `
-- 1. Create users table
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    username VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    role VARCHAR(50) DEFAULT 'user' CHECK (role IN ('admin', 'user'))
);

-- 2. Create assets table
CREATE TABLE assets (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    name VARCHAR(255) NOT NULL,
    category VARCHAR(100) NOT NULL,
    total_stock INTEGER NOT NULL DEFAULT 0 CHECK (total_stock >= 0),
    available INTEGER NOT NULL DEFAULT 0 CHECK (available >= 0)
);

-- 3. Create loans table
CREATE TABLE loans (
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

-- 4. Create notifications table
CREATE TABLE notifications (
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

-- Create indexes
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_loans_user_id ON loans(user_id);
CREATE INDEX idx_loans_asset_id ON loans(asset_id);
CREATE INDEX idx_loans_status ON loans(status);
CREATE INDEX idx_notifications_user_id ON notifications(user_id);
CREATE INDEX idx_notifications_is_read ON notifications(is_read);

-- Insert initial admin user (password: admin123)
INSERT INTO users (username, password, role) VALUES
('admin', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'admin');

-- Insert sample assets
INSERT INTO assets (name, category, total_stock, available) VALUES
('Laptop Dell Inspiron', 'Elektronik', 10, 8),
('Proyektor Epson', 'Elektronik', 5, 5),
('Buku Programming', 'Buku', 20, 15),
('Kabel HDMI', 'Aksesoris', 15, 12);
`

	_, err = db.Exec(migrationSQL)
	if err != nil {
		log.Fatal("Failed to execute migration SQL:", err)
	}

	fmt.Println("✅ All tables created successfully!")
	fmt.Println("✅ Initial data inserted!")
}
