package repository

import (
	"database/sql"

	"github.com/ziadev-10/pixelforge/backend/internal/model"
)

// Fungsi untuk nest akses database buat tabel registrasi. Return error kalau gagal.
type RegistrationRepository struct {
	db *sql.DB
}

func NewRegistrationRepository(db *sql.DB) *RegistrationRepository {
	return &RegistrationRepository{db: db}
}

// Migrate membuat tabel registrations (jika belum)
// Call saat aplikasi start
func (r *RegistrationRepository) Migrate() error {
	query := `
	CREATE TABLE IF NOT EXISTS registrations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nama TEXT NOT NULL,
		email TEXT NOT NULL,
		telepon TEXT NOT NULL,
		program TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`
	_, err := r.db.Exec(query)
	return err
}

// Fungsi utk menyimpan satu pendaftaran baru dan mengembalikan ID-nya.
func (r *RegistrationRepository) CreateRegistration(req model.RegisterRequest) (int64, error) {
	query := `
		INSERT INTO registrations (nama, email, telepon, program)
		VALUES (?, ?, ?, ?)
	`
	result, err := r.db.Exec(query, req.Nama, req.Email, req.Telepon, req.Program)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}
