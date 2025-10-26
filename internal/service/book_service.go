package service

import (
	"errors"
	"graded-challenge-p2w2/internal/domain"
	"graded-challenge-p2w2/internal/repository"
	"log/slog"
	"strconv"
)

type BookService interface {
	GetAllBooks(genreID string) ([]domain.Book, error)
	GetBookByID(id string) (*domain.Book, error)
}

type bookService struct {
	repo   repository.BookRepository
	logger *slog.Logger
}

func NewBookService(logger *slog.Logger, repo repository.BookRepository) BookService {
	return &bookService{logger: logger, repo: repo}
}

func (s *bookService) GetAllBooks(genreID string) ([]domain.Book, error) {
	if genreID != "" {
		id, err := strconv.ParseUint(genreID, 10, 32)
		if err != nil {
			s.logger.Error("invalid genreID", slog.Any("error", err))
			return nil, errors.New("invalid genre id")
		}

		books, err := s.repo.GetByGenre(uint(id))
		if err != nil {
			s.logger.Error("failed to get books by genre", slog.Any("error", err))
			return nil, errors.New("failed to retrieve books")
		}

		return books, nil
	}

	books, err := s.repo.GetAll()
	if err != nil {
		s.logger.Error("failed to get all books", slog.Any("error", err))
		return nil, errors.New("failed to retrieve books")
	}

	return books, nil
}

func (s *bookService) GetBookByID(id string) (*domain.Book, error) {
	bookID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return nil, errors.New("invalid book ID format")
	}

	book, err := s.repo.GetByID(uint(bookID))
	if err != nil {
		s.logger.Error("book not found", slog.Any("error", err))
		return nil, errors.New("book not found")
	}

	return book, nil
}
