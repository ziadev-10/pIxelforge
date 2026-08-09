package model

import "time"

// Struct Payload JSON yang dikirim frontend dari form pendaftaran
type RegisterRequest struct {
	Nama    string `json:"nama"`
	Email   string `json:"email"`
	Telepon string `json:"telepon"`
	Program string `json:"program"`
}

// Struct berisi balasan untuk frontend setelah berhasil mendaftar
type RegisterResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

// Struct berisi data yang akan tersimpan di tabel registrasi
type Registration struct {
	ID        int64     `json:"id"`
	Nama      string    `json:"nama"`
	Email     string    `json:"email"`
	Telepon   string    `json:"telepon"`
	Program   string    `json:"program"`
	CreatedAt time.Time `json:"created_at"`
}

// Variabel untuk menyimpan program yang tersedia
var ValidPrograms = map[string]bool{
	"Web Fundamentals": true,
	"Frontend Dev":     true,
	"Full Deployment":  true,
}
