package service

import (
	"errors"
	"graded-challenge-p2w2/internal/domain"
	"graded-challenge-p2w2/internal/repository"
	"log/slog"
	"strconv"
	"time"
)

type LoanService interface {
	CreateLoan(userID string, bookID uint, duration int) (*domain.Loan, error)
	GetUserLoans(userID string) ([]domain.Loan, error)
}

type loanService struct {
	loanRepo repository.LoanRepository
	bookRepo repository.BookRepository
	userRepo repository.UserRepository
	logger   *slog.Logger
}

func NewLoanService(logger *slog.Logger, loanRepo repository.LoanRepository, bookRepo repository.BookRepository, userRepo repository.UserRepository) LoanService {
	return &loanService{logger: logger, loanRepo: loanRepo, bookRepo: bookRepo, userRepo: userRepo}
}

func (s *loanService) CreateLoan(userID string, bookID uint, duration int) (*domain.Loan, error) {
	if duration < 1 || duration > 30 {
		return nil, errors.New("duration must be between 1 and 30 days")
	}

	uid, err := strconv.ParseUint(userID, 10, 32)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	user, err := s.userRepo.GetByID(uint(uid))
	if err != nil {
		s.logger.Error("user not found", slog.Any("error", err))
		return nil, errors.New("user not found")
	}

	book, err := s.bookRepo.GetByID(bookID)
	if err != nil {
		s.logger.Error("book not found", slog.Any("error", err))
		return nil, errors.New("book not found")
	}

	age := calculateAge(user.DateOfBirth)
	if age < book.MinAgeRestriction {
		s.logger.Warn("age restriction not met")
		return nil, errors.New("user does not meet minimum age requirement")
	}

	now := time.Now()
	loan := &domain.Loan{
		UserID:   uint(uid),
		BookID:   bookID,
		LoanDate: now,
		DueDate:  now.AddDate(0, 0, duration),
		Duration: duration,
	}

	err = s.loanRepo.Create(loan)
	if err != nil {
		s.logger.Error("failed to create loan", slog.Any("error", err))
		return nil, errors.New("failed to create loan")
	}

	loan.Book = *book
	loan.User = *user

	return loan, nil
}

func (s *loanService) GetUserLoans(userID string) ([]domain.Loan, error) {
	uid, err := strconv.ParseUint(userID, 10, 32)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	loans, err := s.loanRepo.GetByUserID(uint(uid))
	if err != nil {
		s.logger.Error("failed to get user loans", slog.Any("error", err))
		return nil, errors.New("failed to retrieve loan history")
	}

	return loans, nil
}

func calculateAge(birthDate time.Time) int {
	now := time.Now()
	age := now.Year() - birthDate.Year()

	if now.YearDay() < birthDate.YearDay() {
		age--
	}

	return age
}
