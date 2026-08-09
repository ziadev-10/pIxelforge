# Backend PixelForge (Temporary)

Backend Go untuk PixelForge Academy landing page. Menangani endpoint
`POST /api/register` yang dipanggil dari form pendaftaran di frontend.

## Urutan Run Terminal

```bash
cd backend
go mod tidy      # download dependency (go-sqlite3)
go run main.go
```

!Buat Sementara!
Server jalan di localhost. Karena `main.go` juga ada
folder `../frontend` sebagai file statis, kamu bisa langsung buka
localhost yg muncul di browser untuk test end-to-end (isi form
pendaftaran, cek apakah masuk ke `pixelforge.db`(Database akhir pake SQL)). 

## Struktur

```
backend/
├── main.go                          # entry point, setup DB & router
├── internal/
│   ├── model/registration.go        # struct request/response/data
│   ├── validator/registration.go    # validasi server-side
│   ├── repository/registration.go   # akses SQLite
│   └── handler/
│       ├── registration.go          # handler POST /api/register
│       └── middleware.go            # CORS
└── pixelforge.db                    # dibuat otomatis saat pertama run
```

## Catatan

- `go-sqlite3` pakai cgo, jadi pastikan ada C compiler terinstal
  (biasanya sudah ada di Linux/Mac; di Windows perlu gcc, mis. lewat
  MSYS2/TDM-GCC), atau `set CGO_ENABLED=1`.
- Buat production, ganti `Access-Control-Allow-Origin: *` di
  `middleware pakai domain frontend asli.
- Endpoint admin (lihat daftar pendaftar) belum dibuat — bisa
  ditambahkan nanti sebagai `GET /api/registrations`.