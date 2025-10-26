## Book Rental API
API lengkap untuk platform penyewaan buku dengan fitur autentikasi, manajemen buku, dan analytics untuk admin.

## Features

### User Features
- Register akun baru dengan validasi
- Login dengan JWT authentication
- Lihat profile dengan history peminjaman
- Browse books dengan filter genre
- Pinjam buku dengan validasi umur

### Admin Features
- Statistik author (jumlah buku published)
- Statistik genre (jumlah peminjaman)
- Top 5 users dengan peminjaman terbanyak


## 🛠 Tech Stack

- **Language**: Go 1.21+
- **Framework**: Echo v4
- **ORM**: GORM
- **Database**: PostgreSQL
- **Authentication**: JWT (golang-jwt)
- **Password**: bcrypt
- **Validation**: go-playground/validator
- **Documentation**: Swagger (swaggo)
- **Environment**: godotenv

# Project Structure

```
graded-challenge-p2w2/
├── cmd/
│   └── main.go                 # Entry point aplikasi
├── internal/
│   ├── domain/                 # Domain models/entities
│   │   └── *.go
│   ├── repository/             # Data access layer
│   │   ├── user_repository.go
│   │   ├── book_repository.go
│   │   ├── loan_repository.go
│   │   └── author_repository.go
│   ├── service/                # Business logic layer
│   │   ├── user_service.go
│   │   ├── book_service.go
│   │   ├── loan_service.go
│   │   └── admin_service.go
│   └── handler/                # HTTP handlers
│       ├── user_handler.go
│       ├── book_handler.go
│       ├── loan_handler.go
│       └── admin_handler.go
├── pkg/
│   ├── db/
│   │   └── postgres.go         # Database connection
│   └── middleware/
│       └── middleware.go       # JWT middleware
├── docs/                       # Swagger generated docs
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── migrations/
│   └── ddl.sql                 # Database schema & seeding
├── .env.example                # Environment template
├── go.mod
├── go.sum
├── ERD.md                      # Database ERD documentation
└── README.md
```