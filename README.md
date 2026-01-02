# 🚀 Go Simple REST API

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)

REST API sederhana menggunakan **Go (Golang)** dengan `net/http` standard library untuk pembelajaran backend development.

## ✨ Features

- ✅ **Full CRUD Operations** (Create, Read, Update, Delete)
- ✅ **Clean Architecture** (models, handlers, repository, utils)
- ✅ **Input Validation**
- ✅ **Error Handling**
- ✅ **Thread-Safe** dengan sync.Mutex
- ✅ **In-Memory Storage** (tanpa database)
- ✅ **RESTful API Design**

## 🛠️ Tech Stack

- **Language**: Go 1.21+
- **Framework**: net/http (standard library)
- **Storage**: In-memory (slice)
- **Architecture**: Clean Architecture pattern

## 📁 Project Structure
```
go-simple-rest-api/
├── main.go              # Entry point aplikasi
├── go.mod               # Go module dependencies
├── models/
│   └── user.go         # Struct User & validasi
├── handlers/
│   └── user_handler.go # Logic CRUD operations
├── repository/
│   └── user_repo.go    # In-memory storage
└── utils/
    └── response.go     # JSON response helpers
```

## 🚀 Quick Start

### Prerequisites

- Go 1.21 atau lebih tinggi
- PowerShell/CMD untuk testing

### Installation
```bash
# Clone repository
git clone https://github.com/yourusername/go-simple-rest-api.git
cd go-simple-rest-api

# Initialize Go module (jika belum)
go mod init go-simple-rest-api

# Run server
go run main.go
```

Server akan berjalan di `http://localhost:8080`

## 📚 API Endpoints

| Method | Endpoint | Description | Status Code |
|--------|----------|-------------|-------------|
| GET | `/users` | Get all users | 200 OK |
| GET | `/users/:id` | Get user by ID | 200 OK / 404 |
| POST | `/users` | Create new user | 201 Created / 400 |
| PUT | `/users/:id` | Update user | 200 OK / 400 / 404 |
| DELETE | `/users/:id` | Delete user | 200 OK / 404 |

## 🧪 Testing Examples

### PowerShell (Windows)

#### Create User
```powershell
$json = '{"name":"Budi Santoso","email":"budi@example.com"}'
Invoke-WebRequest -Uri http://localhost:8080/users -Method POST -Body $json -ContentType "application/json" | Select-Object -ExpandProperty Content
```

#### Get All Users
```powershell
Invoke-WebRequest -Uri http://localhost:8080/users -Method GET | Select-Object -ExpandProperty Content
```

#### Get User by ID
```powershell
Invoke-WebRequest -Uri http://localhost:8080/users/1 -Method GET | Select-Object -ExpandProperty Content
```

#### Update User
```powershell
$json = '{"name":"Budi Updated","email":"budi.new@example.com"}'
Invoke-WebRequest -Uri http://localhost:8080/users/1 -Method PUT -Body $json -ContentType "application/json" | Select-Object -ExpandProperty Content
```

#### Delete User
```powershell
Invoke-WebRequest -Uri http://localhost:8080/users/1 -Method DELETE | Select-Object -ExpandProperty Content
```

### Bash/CMD (Linux/Mac/Git Bash)
```bash
# Create user
curl -X POST http://localhost:8080/users -H "Content-Type: application/json" -d '{"name":"Budi","email":"budi@example.com"}'

# Get all users
curl http://localhost:8080/users

# Get user by ID
curl http://localhost:8080/users/1

# Update user
curl -X PUT http://localhost:8080/users/1 -H "Content-Type: application/json" -d '{"name":"Budi Updated","email":"new@example.com"}'

# Delete user
curl -X DELETE http://localhost:8080/users/1
```

## 📖 What I Learned

- ✅ **Routing Manual** dengan net/http
- ✅ **JSON Parsing** request & response
- ✅ **Clean Architecture** pattern
- ✅ **Repository Pattern** untuk data access
- ✅ **Dependency Injection**
- ✅ **Error Handling** yang proper
- ✅ **Thread Safety** dengan Mutex
- ✅ **RESTful API** best practices

## 🎯 Next Steps

- [ ] Tambahkan unit tests
- [ ] Implementasi middleware (logging, CORS)
- [ ] Ganti in-memory storage dengan database (SQLite/PostgreSQL)
- [ ] Tambahkan authentication (JWT)
- [ ] Implementasi pagination & filtering
- [ ] Deploy ke cloud (Railway, Heroku, Render)

## 📝 License

MIT License - feel free to use this project for learning!

## 🤝 Contributing

This is a learning project! Feel free to:
- Fork the repository
- Create feature branch
- Submit pull request

## 👨‍💻 Author

**[Your Name]** - Backend Learning Journey

---

⭐ **Star this repo** if you find it helpful for learning Go backend development!

```
GO-SIMPLE-REST-API/
├── screenshots/          ← Folder baru
│   ├── create-user.png
│   ├── get-users.png
│   └── postman-test.png
├── handlers/
├── models/
└── ...