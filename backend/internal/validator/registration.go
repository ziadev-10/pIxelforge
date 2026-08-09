package validator

import (
	"regexp"
	"strings"

	"github.com/ziadev-10/pixelforge/backend/internal/model"
)

var (
	emailRegex = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	phoneRegex = regexp.MustCompile(`^[0-9+\-\s]{9,15}$`)
)

// Fungsi untuk run aturan validasi kaya di script.js tapi di server.
// Return slice pesan error; kosong berarti valid.
func ValidateRegisterRequest(req model.RegisterRequest) []string {
	var errors []string

	// Validasi Nama
	if len(strings.TrimSpace(req.Nama)) < 2 {
		errors = append(errors, "Nama wajib diisi (minimal 2 karakter)")
	}

	// Validasi Email
	if !emailRegex.MatchString(req.Email) {
		errors = append(errors, "Email tidak valid. Masukkan email yang benar!")
	}

	// Validasi Telepon
	if !phoneRegex.MatchString(req.Telepon) {
		errors = append(errors, "Telepon tidak valid. Masukkan nomor telepon yang benar!")
	}

	// Validasi Program
	if !model.ValidPrograms[req.Program] {
		errors = append(errors, "Program tidak valid. Pilih salah satu program yang tersedia!")
	}

	return errors
}
