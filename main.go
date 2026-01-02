package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	
	"go-simple-rest-api/handlers"
	"go-simple-rest-api/repository"
)

func main() {
	// Inisialisasi repository (tempat data disimpan di memory)
	userRepo := repository.NewUserRepository()
	
	// Inisialisasi handler dengan dependency injection
	userHandler := handlers.NewUserHandler(userRepo)
	
	// ===== ROUTING MANUAL DENGAN net/http =====
	// Pattern "/users" untuk list & create
	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			userHandler.GetUsers(w, r)      // GET /users
		case http.MethodPost:
			userHandler.CreateUser(w, r)    // POST /users
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	
	// Pattern "/users/" untuk get by ID, update, delete
	// Perhatikan ada trailing slash "/" untuk matching /users/1, /users/2, dst
	http.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		// Extract ID dari URL path
		// Contoh: /users/1 → id = "1"
		path := strings.TrimPrefix(r.URL.Path, "/users/")
		id, err := strconv.Atoi(path)
		if err != nil || id <= 0 {
			http.Error(w, "Invalid user ID", http.StatusBadRequest)
			return
		}
		
		switch r.Method {
		case http.MethodGet:
			userHandler.GetUserByID(w, r, id)    // GET /users/:id
		case http.MethodPut:
			userHandler.UpdateUser(w, r, id)     // PUT /users/:id
		case http.MethodDelete:
			userHandler.DeleteUser(w, r, id)     // DELETE /users/:id
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	
	// Server info
	port := ":8080"
	fmt.Println("🚀 Server running on http://localhost" + port)
	fmt.Println("📚 Available Endpoints:")
	fmt.Println("   GET    /users      → Get all users")
	fmt.Println("   POST   /users      → Create new user")
	fmt.Println("   GET    /users/:id  → Get user by ID")
	fmt.Println("   PUT    /users/:id  → Update user")
	fmt.Println("   DELETE /users/:id  → Delete user")
	fmt.Println()
	
	// Start server (blocking operation)
	log.Fatal(http.ListenAndServe(port, nil))
}