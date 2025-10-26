package service

import (
	"errors"
	"graded-challenge-p2w2/internal/repository"
	"log/slog"
)

type AdminService interface {
	GetAuthorStats() ([]map[string]any, error)
	GetGenreStats() ([]map[string]any, error)
	GetTopBorrowers(limit int) ([]map[string]any, error)
}

type adminService struct {
	authorRepo repository.AuthorRepository
	loanRepo   repository.LoanRepository
	logger     *slog.Logger
}

func NewAdminService(logger *slog.Logger, authorRepo repository.AuthorRepository, loanRepo repository.LoanRepository) AdminService {
	return &adminService{
		logger:     logger,
		authorRepo: authorRepo,
		loanRepo:   loanRepo,
	}
}

func (s *adminService) GetAuthorStats() ([]map[string]any, error) {
	results, err := s.authorRepo.GetAuthorStats()
	if err != nil {
		s.logger.Error("failed to get author stats", slog.Any("error", err))
		return nil, errors.New("failed to retrieve author statistic")
	}

	return results, nil
}

func (s *adminService) GetGenreStats() ([]map[string]any, error) {
	results, err := s.loanRepo.GetGenreStats()
	if err != nil {
		s.logger.Error("failed to get genre stats", slog.Any("error", err))
		return nil, errors.New("failed to retrieve genre statistic")
	}

	return results, nil
}

func (s *adminService) GetTopBorrowers(limit int) ([]map[string]any, error) {
	if limit <= 0 {
		limit = 5
	}

	results, err := s.loanRepo.GetTopBorrowers(limit)
	if err != nil {
		s.logger.Error("failed to get top borrowers", slog.Any("error", err))
		return nil, errors.New("failed to retrieve top borrowers")
	}

	return results, nil
}
