# Backend PixelForge

Backend Go untuk PixelForge Academy landing page. Menangani pendaftaran
peserta kursus lewat endpoint `POST /api/register` yang dipanggil dari
form di frontend.

## Tech Stack

- **Bahasa**: Go 1.25.5
- **Router**: `net/http` bawaan Go (tanpa framework eksternal)
- **Database**: SQLite (`mattn/go-sqlite3`)

## Menjalankan

```bash
cd backend
go mod tidy      # download dependency (go-sqlite3)
go run main.go
```

Server running di `http://localhost:8080`. Karena `main.go` juga
menyajikan folder `../frontend` sebagai file statis, jadi bisa langsung
buka `http://localhost:8080` di browser untuk test end-to-end (isi
form pendaftaran), lalu cek datanya masuk ke `pixelforge.db` bisa dicek
lewat DBeaver dengan koneksi tipe SQLite).

## Struktur

```
backend/
├── main.go                          # entry point, setup DB & router
├── go.mod / go.sum                  # dependency Go
├── internal/
│   ├── model/registration.go        # struct request/response/data
│   ├── validator/registration.go    # validasi server-side
│   ├── repository/registration.go   # akses SQLite
│   └── handler/
│       ├── registration.go          # handler POST /api/register
│       └── middleware.go            # CORS
└── pixelforge.db                    # dibuat otomatis saat pertama run (di-gitignore)
```

## API

### `POST /api/register`

Mendaftarkan peserta baru ke salah satu program kursus.

**Request body**
```json
{
  "nama": "Zahra Fauziah",
  "email": "zahra@example.com",
  "telepon": "081234567890",
  "program": "Web Fundamentals"
}
```

Nilai `program` harus salah satu dari: `Web Fundamentals`, `Frontend Dev`,
`Full Deployment` (harus sinkron dengan pilihan `<select>` di frontend).

**Response — sukses (200)**
```json
{
  "success": true
}
```

**Response — validasi gagal (422)**
```json
{
  "success": false,
  "message": "Masukkan email yang valid."
}
```

**Response — error server (500)**
```json
{
  "success": false,
  "message": "Terjadi kesalahan, coba lagi ya."
}
```

Validasi (nama, format email, format telepon, program valid) dijalankan
di server, terlepas dari validasi yang sudah ada di sisi frontend.

## Catatan

- `go-sqlite3` pakai cgo, jadi pastikan ada C compiler terinstal
  (Di Windows perlu gcc, misalnya
  lewat MSYS2/TDM-GCC), atau set `CGO_ENABLED=1`.
- Untuk production, ganti `Access-Control-Allow-Origin: *` di
  `internal/handler/middleware.go` dengan domain frontend asli
  (mis. `https://p-ixelforge.vercel.app`).
- Endpoint admin (lihat daftar pendaftar) belum dibuat — rencana
  selanjutnya sebagai `GET /api/registrations`.