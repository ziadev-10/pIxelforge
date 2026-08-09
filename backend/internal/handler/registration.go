package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/ziadev-10/pixelforge/backend/internal/model"
	"github.com/ziadev-10/pixelforge/backend/internal/repository"
	"github.com/ziadev-10/pixelforge/backend/internal/validator"
)

type RegistrationHandler struct {
	// field utk repository
	repo *repository.RegistrationRepository
}

func NewRegistrationHandler(repo *repository.RegistrationRepository) *RegistrationHandler {
	return &RegistrationHandler{repo: repo}
}

// Register untuk menangani POST /api/register.
func (h *RegistrationHandler) Register(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(model.RegisterResponse{
			Success: false,
			Message: "Method not allowed!",
		})
		return
	}

	var req model.RegisterRequest
	if error := json.NewDecoder(r.Body).Decode(&req); error != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(model.RegisterResponse{
			Success: false,
			Message: "Invalid request payload!",
		})
		return
	}

	if errors := validator.ValidateRegisterRequest(req); len(errors) > 0 {
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(model.RegisterResponse{
			Success: false,
			Message: strings.Join(errors, "; "),
		})
		return
	}

	if _, error := h.repo.CreateRegistration(req); error != nil {
		log.Printf("Gagal menyimpan pendaftaran: %v", error)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(model.RegisterResponse{
			Success: false,
			Message: "Failed to save registration!",
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(model.RegisterResponse{
		Success: true,
	})
}
