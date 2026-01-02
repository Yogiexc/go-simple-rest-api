package models

import (
	"errors"
	"strings"
)

// User adalah model data untuk user
// JSON tags digunakan untuk mapping struct ke JSON
type User struct {
	ID    int    `json:"id"`    // Auto-increment ID
	Name  string `json:"name"`  // Nama user
	Email string `json:"email"` // Email user
}

// Validate melakukan validasi data user
// Return error jika ada field yang tidak valid
func (u *User) Validate() error {
	// Trim whitespace untuk menghindari input " " dianggap valid
	u.Name = strings.TrimSpace(u.Name)
	u.Email = strings.TrimSpace(u.Email)
	
	// Validasi name tidak boleh kosong
	if u.Name == "" {
		return errors.New("name tidak boleh kosong")
	}
	
	// Validasi email tidak boleh kosong
	if u.Email == "" {
		return errors.New("email tidak boleh kosong")
	}
	
	// Validasi sederhana: email harus mengandung "@"
	if !strings.Contains(u.Email, "@") {
		return errors.New("format email tidak valid, harus mengandung @")
	}
	
	return nil
}