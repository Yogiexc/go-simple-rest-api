package repository

import (
	"errors"
	"go-simple-rest-api/models"
	"sync"
)

// UserRepository bertanggung jawab untuk penyimpanan data user
// Ini adalah layer yang memisahkan logic bisnis dari storage
type UserRepository struct {
	users  []models.User // In-memory storage menggunakan slice
	nextID int           // Counter untuk auto-increment ID
	mu     sync.Mutex    // Mutex untuk thread-safety (mencegah race condition)
}

// NewUserRepository adalah constructor untuk membuat instance baru
func NewUserRepository() *UserRepository {
	return &UserRepository{
		users:  []models.User{},
		nextID: 1,
	}
}

// GetAll mengembalikan semua user yang tersimpan
func (r *UserRepository) GetAll() []models.User {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// Return copy dari slice untuk hindari race condition
	return r.users
}

// GetByID mencari user berdasarkan ID
func (r *UserRepository) GetByID(id int) (models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// Loop untuk cari user dengan ID yang sesuai
	for _, user := range r.users {
		if user.ID == id {
			return user, nil
		}
	}
	
	// Jika tidak ketemu, return error
	return models.User{}, errors.New("user tidak ditemukan")
}

// Create menambahkan user baru ke storage
func (r *UserRepository) Create(user models.User) models.User {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// Auto-increment ID
	user.ID = r.nextID
	r.nextID++
	
	// Append ke slice (in-memory storage)
	r.users = append(r.users, user)
	
	return user
}

// Update memperbarui data user yang sudah ada
func (r *UserRepository) Update(id int, updatedUser models.User) (models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// Cari index user dengan ID yang sesuai
	for i, user := range r.users {
		if user.ID == id {
			// Update data tapi keep ID tetap sama
			updatedUser.ID = id
			r.users[i] = updatedUser
			return updatedUser, nil
		}
	}
	
	// Jika tidak ketemu, return error
	return models.User{}, errors.New("user tidak ditemukan")
}

// Delete menghapus user dari storage
func (r *UserRepository) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// Cari index user dengan ID yang sesuai
	for i, user := range r.users {
		if user.ID == id {
			// Hapus dari slice menggunakan trick append
			// users[:i] → semua element sebelum index i
			// users[i+1:] → semua element setelah index i
			r.users = append(r.users[:i], r.users[i+1:]...)
			return nil
		}
	}
	
	// Jika tidak ketemu, return error
	return errors.New("user tidak ditemukan")
}