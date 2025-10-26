package repository

import (
	"graded-challenge-p2w2/internal/domain"

	"gorm.io/gorm"
)

type LoanRepository interface {
	Create(loan *domain.Loan) error
	GetByUserID(userID uint) ([]domain.Loan, error)
	GetTopBorrowers(limit int) ([]map[string]any, error)
	GetGenreStats() ([]map[string]any, error)
}

type loanRepository struct {
	DB *gorm.DB
}

func NewLoanRepository(db *gorm.DB) LoanRepository {
	return &loanRepository{DB: db}
}

func (r *loanRepository) Create(loan *domain.Loan) error {
	return r.DB.Create(loan).Error
}

func (r *loanRepository) GetByUserID(userID uint) ([]domain.Loan, error) {
	var loans []domain.Loan

	err := r.DB.Preload("Book").Preload("Book.Author").Where("user_id = ?", userID).Order("loan_date DESC").Find(&loans).Error
	if err != nil {
		return nil, err
	}

	return loans, nil
}

func (r *loanRepository) GetTopBorrowers(limit int) ([]map[string]any, error) {
	var results []map[string]any

	err := r.DB.Table("loans").
		Select(`users.id as user_id, CONCAT(users.first_name, ' ', users.last_name) as full_name, users.email, COUNT(loans.id) as total_loans`).
		Joins("JOIN users ON users.id = loans.user_id").Group("users.id, users.first_name, users.last_name, users.email").
		Order("total_loans DESC").Limit(limit).Scan(&results).Error
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (r *loanRepository) GetGenreStats() ([]map[string]any, error) {
	var results []map[string]any

	err := r.DB.Table("loans").
		Select(`genres.id as genre_id, genres.name as genre_name, COUNT(loans.id) as total_loans`).
		Joins("JOIN books ON books.id = loans.book_id").Joins("JOIN book_genres ON book_genres.book_id = books.id").
		Joins("JOIN genres ON genres.id = book_genres.genre_id").Group("genres.id, genres.name").Order("total_loans DESC").Scan(&results).Error

	if err != nil {
		return nil, err
	}

	return results, nil
}
