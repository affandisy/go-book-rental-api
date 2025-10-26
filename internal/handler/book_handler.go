package handler

import (
	"graded-challenge-p2w2/internal/service"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
)

type BookHandler struct {
	logger  *slog.Logger
	bookSvc service.BookService
}

func NewBookHandler(logger *slog.Logger, bookSvc service.BookService) *BookHandler {
	return &BookHandler{
		logger:  logger,
		bookSvc: bookSvc,
	}
}

func (h *BookHandler) GetBooks(echo echo.Context) error {
	genreID := echo.QueryParam("genre")

	books, err := h.bookSvc.GetAllBooks(genreID)
	if err != nil {
		h.logger.Error("failed to get books", slog.Any("error", err))
		return echo.JSON(http.StatusInternalServerError, map[string]any{
			"message": "Failed to retrieve books",
		})
	}

	return echo.JSON(http.StatusOK, map[string]any{
		"message": "Books retrieved successfully",
		"data":    books,
	})
}
