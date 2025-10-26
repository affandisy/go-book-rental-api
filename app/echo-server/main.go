package main

import (
	"graded-challenge-p2w2/internal/handler"
	"graded-challenge-p2w2/internal/middleware"
	"graded-challenge-p2w2/internal/repository"
	"graded-challenge-p2w2/internal/service"
	"graded-challenge-p2w2/pkg/db"
	"log"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Missing .env file")
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	conn := db.InitPostgresGORM()

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("Missing jwt secret")
	}

	// Repository Layer
	userRepo := repository.NewUserRepository(conn)
	bookRepo := repository.NewBookRepository(conn)
	loanRepo := repository.NewLoanRepository(conn)
	authorRepo := repository.NewAuthorRepository(conn)

	// Service Layer
	userService := service.NewUserService(logger, userRepo, loanRepo, jwtSecret)
	bookService := service.NewBookService(logger, bookRepo)
	loanService := service.NewLoanService(logger, loanRepo, bookRepo, userRepo)
	adminService := service.NewAdminService(logger, authorRepo, loanRepo)

	// Handler Layer
	userHandler := handler.NewUserHandler(logger, userService)
	bookHandler := handler.NewBookHandler(logger, bookService)
	loanHandler := handler.NewLoanHandler(logger, loanService)
	adminHandler := handler.NewAdminHandler(logger, adminService)

	// Initialize echo
	echo := echo.New()

	// built-in middleware
	echo.Use(echomiddleware.Logger())
	echo.Use(echomiddleware.Recover())
	echo.Use(echomiddleware.CORS())

	// API Routes
	// Public endpoint
	echo.POST("/users/register", userHandler.Register)
	echo.POST("/users/login", userHandler.Login)

	// Private
	protected := echo.Group("")
	protected.Use(middleware.JWTMiddleware(jwtSecret))

	// User endpoint
	protected.GET("/users/me", userHandler.GetMe)

	// Book endpoint
	protected.GET("/books", bookHandler.GetBooks)

	// Loan endpoint
	protected.POST("/loans", loanHandler.CreateLoan)

	// Admin endpoint
	admin := echo.Group("/admin")
	admin.GET("/authors", adminHandler.GetAuthors)
	admin.GET("/genres", adminHandler.GetGenres)
	admin.GET("/users", adminHandler.GetTopUsers)

	// PORT
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Start Server
	logger.Info("Starting server", slog.String("port", port))
	if err := echo.Start(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

}
