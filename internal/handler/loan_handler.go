package handler

import (
	"graded-challenge-p2w2/internal/service"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type LoanHandler struct {
	logger  *slog.Logger
	loanSvc service.LoanService
}

func NewLoanHandler(logger *slog.Logger, loanSvc service.LoanService) *LoanHandler {
	return &LoanHandler{
		logger:  logger,
		loanSvc: loanSvc,
	}
}

type createLoanRequest struct {
	BookID   uint `json:"book_id" validate:"required,min=1"`
	Duration int  `json:"duration" validate:"required,min=1,max=30"`
}

func (h *LoanHandler) CreateLoan(echo echo.Context) error {
	userID, ok := echo.Get("id").(string)
	if !ok {
		h.logger.Error("user ID not found in context")
		return echo.JSON(http.StatusUnauthorized, map[string]any{
			"message": "Unauthorized",
		})
	}

	request := new(createLoanRequest)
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

	loan, err := h.loanSvc.CreateLoan(userID, request.BookID, request.Duration)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return echo.JSON(http.StatusNotFound, map[string]any{
				"message": err.Error(),
			})
		}

		if strings.Contains(err.Error(), "age requirement") {
			return echo.JSON(http.StatusBadRequest, map[string]any{
				"message": err.Error(),
			})
		}

		if strings.Contains(err.Error(), "duration") {
			return echo.JSON(http.StatusBadRequest, map[string]any{
				"message": err.Error(),
			})
		}

		h.logger.Error("failed to create loan", slog.Any("error", err))
		return echo.JSON(http.StatusInternalServerError, map[string]interface{}{
			"message": "Failed to create loan",
		})
	}

	responseData := map[string]any{
		"loan_id": loan.ID,
		"book": map[string]any{
			"id":    loan.Book.ID,
			"title": loan.Book.Title,
		},
		"loan_date": loan.LoanDate.Format("2006-01-02"),
		"due_date":  loan.DueDate.Format("2006-01-02"),
		"duration":  loan.Duration,
	}

	return echo.JSON(http.StatusCreated, map[string]any{
		"message": "Loan created successfully",
		"data":    responseData,
	})
}
