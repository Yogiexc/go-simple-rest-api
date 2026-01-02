package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	
	"go-simple-rest-api/models"
	"go-simple-rest-api/repository"
	"go-simple-rest-api/utils"
)

// UserHandler menangani semua request terkait user
type UserHandler struct {
	repo *repository.UserRepository
}

// NewUserHandler adalah constructor dengan dependency injection
func NewUserHandler(repo *repository.UserRepository) *UserHandler {
	return &UserHandler{repo: repo}
}

// ===== GET /users - Ambil semua user =====
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users := h.repo.GetAll()
	utils.WriteJSON(w, http.StatusOK, users)
}

// ===== GET /users/:id - Ambil user berdasarkan ID =====
func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request, id int) {
	user, err := h.repo.GetByID(id)
	if err != nil {
		utils.WriteError(w, http.StatusNotFound, err.Error())
		return
	}
	
	utils.WriteJSON(w, http.StatusOK, user)
}

// ===== POST /users - Buat user baru =====
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	// 1. Baca request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "gagal membaca request body")
		return
	}
	defer r.Body.Close()
	
	// 2. Parse JSON ke struct User
	var user models.User
	if err := json.Unmarshal(body, &user); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}
	
	// 3. Validasi input
	if err := user.Validate(); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	
	// 4. Simpan ke repository
	createdUser := h.repo.Create(user)
	
	// 5. Return response dengan status 201 Created
	utils.WriteJSON(w, http.StatusCreated, createdUser)
}

// ===== PUT /users/:id - Update user =====
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request, id int) {
	// 1. Baca request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "gagal membaca request body")
		return
	}
	defer r.Body.Close()
	
	// 2. Parse JSON ke struct User
	var user models.User
	if err := json.Unmarshal(body, &user); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}
	
	// 3. Validasi input
	if err := user.Validate(); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	
	// 4. Update di repository
	updatedUser, err := h.repo.Update(id, user)
	if err != nil {
		utils.WriteError(w, http.StatusNotFound, err.Error())
		return
	}
	
	// 5. Return updated user
	utils.WriteJSON(w, http.StatusOK, updatedUser)
}

// ===== DELETE /users/:id - Hapus user =====
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request, id int) {
	// 1. Hapus dari repository
	err := h.repo.Delete(id)
	if err != nil {
		utils.WriteError(w, http.StatusNotFound, err.Error())
		return
	}
	
	// 2. Return success message
	// Status 200 OK dengan message sukses
	response := map[string]interface{}{
		"message": "user berhasil dihapus",
		"id":      id,
	}
	utils.WriteJSON(w, http.StatusOK, response)
}