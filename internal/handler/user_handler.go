package handler

import (
	"graded-challenge-p2w2/internal/domain"
	"graded-challenge-p2w2/internal/service"
	"log/slog"
	"net/http"
	"strings"
	"time"

	// "github.com/go-playground/validator"
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	logger  *slog.Logger
	userSvc service.UserService
}

func NewUserHandler(logger *slog.Logger, service service.UserService) *UserHandler {
	return &UserHandler{
		logger:  logger,
		userSvc: service,
	}
}

type userRegisterRequest struct {
	FirstName   string `json:"first_name" validate:"required, min=2, max=50"`
	LastName    string `json:"last_name" validate:"required, min=2, max=50"`
	Username    string `json:"username" validate:"required, min=3, max=50"`
	Email       string `json:"email" validate:"required, email"`
	Password    string `json:"password" validate:"required,min=6"`
	DateOfBirth string `json:"date_of_birth" validate:"required"`
}

// POST /users/register
func (h *UserHandler) Register(echo echo.Context) error {
	request := new(userRegisterRequest)
	if err := echo.Bind(request); err != nil {
		h.logger.Error("failed to bind request", slog.Any("error", err))
		return echo.JSON(http.StatusBadRequest, map[string]any{
			"message": "Invalid request format",
		})
	}

	if err := validator.New().Struct(request); err != nil {
		h.logger.Error("validation failed", slog.Any("error", err))
		return echo.JSON(http.StatusBadRequest, map[string]any{
			"message": "Validation failed",
			"errors":  err.Error(),
		})
	}

	dateOfBirth, err := time.Parse("2006-01-02", request.DateOfBirth)
	if err != nil {
		h.logger.Error("invalid date format", slog.Any("error", err))
		return echo.JSON(http.StatusBadRequest, map[string]any{
			"message": "Invalid date format. Use YYYY-MM-DD",
		})
	}

	user := &domain.User{
		FirstName:   request.FirstName,
		LastName:    request.LastName,
		Username:    request.Username,
		Email:       request.Email,
		Password:    request.Password,
		DateOfBirth: dateOfBirth,
	}

	err = h.userSvc.Register(user)
	if err != nil {
		if strings.Contains(err.Error(), "registered") || strings.Contains(err.Error(), "already") {
			return echo.JSON(http.StatusBadRequest, map[string]any{
				"message": "Email already registered",
			})
		}
		h.logger.Error("registration failed", slog.Any("error", err))
		return echo.JSON(http.StatusInternalServerError, map[string]any{
			"message": "Failed to register user",
		})
	}

	return echo.JSON(http.StatusCreated, map[string]any{
		"message": "User registered successfully",
	})
}

type userLoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// POST /users/login
func (h *UserHandler) Login(echo echo.Context) error {
	request := new(userLoginRequest)
	if err := echo.Bind(request); err != nil {
		h.logger.Error("failed to bind request", slog.Any("error", err))
		return echo.JSON(http.StatusBadRequest, map[string]any{
			"message": "Invalid request format",
		})
	}

	if err := validator.New().Struct(request); err != nil {
		h.logger.Error("validation failed", slog.Any("error", err))
		return echo.JSON(http.StatusBadRequest, map[string]any{
			"message": "Validation failed",
			"errors":  err.Error(),
		})
	}

	accessToken, err := h.userSvc.Login(request.Email, request.Password)
	if err != nil {
		if strings.Contains(err.Error(), "wrong") {
			return echo.JSON(http.StatusUnauthorized, map[string]any{
				"message": "invalid email or password",
			})
		}
		h.logger.Error("login failed", slog.Any("error", err))
		return echo.JSON(http.StatusInternalServerError, map[string]any{
			"message": "Failed to process login",
		})
	}

	return echo.JSON(http.StatusOK, map[string]any{
		"message": "Login successful",
		"data": map[string]string{
			"access_token": accessToken,
		},
	})
}

func (h *UserHandler) GetMe(echo echo.Context) error {
	userID, ok := echo.Get("id").(string)
	if !ok {
		h.logger.Error("user ID not found")
		return echo.JSON(http.StatusUnauthorized, map[string]any{
			"message": "Unauthorized",
		})
	}

	user, loanHistory, err := h.userSvc.GetUserByHistory(userID)
	if err != nil {
		h.logger.Error("failed to get user", slog.Any("error", err))
		return echo.JSON(http.StatusNotFound, map[string]any{
			"message": "user not found",
		})
	}

	formattedLoans := make([]map[string]interface{}, 0)
	for _, loan := range loanHistory {
		formattedLoans = append(formattedLoans, map[string]interface{}{
			"book_title": loan.Book.Title,
			"loan_date":  loan.LoanDate.Format("2006-01-02"),
			"due_date":   loan.DueDate.Format("2006-01-02"),
		})
	}

	responseData := map[string]interface{}{
		"id":            user.ID,
		"full_name":     user.FirstName + " " + user.LastName,
		"email":         user.Email,
		"date_of_birth": user.DateOfBirth.Format("2006-01-02"),
		"loan_history":  formattedLoans,
	}

	return echo.JSON(http.StatusOK, map[string]any{
		"message": "User retrieved successfully",
		"data":    responseData,
	})
}
