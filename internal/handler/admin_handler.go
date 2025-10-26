package handler

import (
	"graded-challenge-p2w2/internal/service"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
)

type AdminHandler struct {
	logger   *slog.Logger
	adminSvc service.AdminService
}

func NewAdminHandler(logger *slog.Logger, adminSvc service.AdminService) *AdminHandler {
	return &AdminHandler{
		logger:   logger,
		adminSvc: adminSvc,
	}
}

func (h *AdminHandler) GetAuthors(echo echo.Context) error {
	results, err := h.adminSvc.GetAuthorStats()
	if err != nil {
		h.logger.Error("failed to get author stats", slog.Any("error", err))
		return echo.JSON(http.StatusInternalServerError, map[string]any{
			"message": "Failed to retrieve author statistic",
		})
	}

	return echo.JSON(http.StatusOK, map[string]any{
		"message": "Author statistic retrieved successfully",
		"data":    results,
	})
}

func (h *AdminHandler) GetGenres(echo echo.Context) error {
	results, err := h.adminSvc.GetGenreStats()
	if err != nil {
		h.logger.Error("failed to get genre stats", slog.Any("error", err))
		return echo.JSON(http.StatusInternalServerError, map[string]any{
			"message": "Failed to retrieve genre statistic",
		})
	}

	return echo.JSON(http.StatusOK, map[string]any{
		"message": "Genre statistic retrieved successfully",
		"data":    results,
	})
}

func (h *AdminHandler) GetTopUsers(echo echo.Context) error {
	results, err := h.adminSvc.GetTopBorrowers(5)
	if err != nil {
		h.logger.Error("failed to get top borrowers", slog.Any("error", err))
		return echo.JSON(http.StatusInternalServerError, map[string]any{
			"message": "Failed to retrieve top borrowers",
		})
	}

	return echo.JSON(http.StatusOK, map[string]any{
		"message": "Top borrowers retrieved successfully",
		"data":    results,
	})
}
