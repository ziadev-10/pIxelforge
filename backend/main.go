package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"

	"github.com/ziadev-10/pixelforge/backend/internal/handler"
	"github.com/ziadev-10/pixelforge/backend/internal/repository"
)

func main() {
	db, err := sql.Open("sqlite3", "./pixelforge.db")
	if err != nil {
		log.Fatalf("Gagal membuka database: %v", err)
	}
	defer db.Close()

	regRepo := repository.NewRegistrationRepository(db)
	if err := regRepo.Migrate(); err != nil {
		log.Fatalf("Gagal melakukan migrasi database: %v", err)
	}

	regHandler := handler.NewRegistrationHandler(regRepo)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/register", regHandler.Register)

	// Serve file statis frontend langsung
	fs := http.FileServer(http.Dir("../frontend"))
	mux.Handle("/", fs)

	address := ":8080"
	log.Printf("Server berjalan di http://localhost%s", address)
	if err := http.ListenAndServe(address, handler.WithCORS(mux)); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
