package repository

import (
	"graded-challenge-p2w2/internal/domain"

	"gorm.io/gorm"
)

type BookRepository interface {
	GetAll() ([]domain.Book, error)
	GetByGenre(genreID uint) ([]domain.Book, error)
	GetByID(id uint) (*domain.Book, error)
}

type bookRepository struct {
	DB *gorm.DB
}

func NewBookRepository(db *gorm.DB) BookRepository {
	return &bookRepository{DB: db}
}

func (r *bookRepository) GetAll() ([]domain.Book, error) {
	var books []domain.Book

	err := r.DB.Preload("Author").Preload("Genres").Find(&books).Error
	if err != nil {
		return nil, err
	}

	return books, nil
}

func (r *bookRepository) GetByGenre(genreID uint) ([]domain.Book, error) {
	var books []domain.Book

	err := r.DB.
		Preload("Author").Preload("Genres").
		Joins("JOIN book_genres ON book_genres.book_id = books.id").
		Where("book_genres.genre_id=?").Find(&books).Error
	if err != nil {
		return nil, err
	}

	return books, nil
}

func (r *bookRepository) GetByID(id uint) (*domain.Book, error) {
	var book domain.Book

	err := r.DB.Preload("Author").Preload("Genres").Where("id = ?", id).First(&book).Error
	if err != nil {
		return nil, err
	}

	return &book, nil
}
