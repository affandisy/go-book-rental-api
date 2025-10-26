package repository

import "gorm.io/gorm"

type AuthorRepository interface {
	GetAuthorStats() ([]map[string]any, error)
}

type authorRepository struct {
	DB *gorm.DB
}

func NewAuthorRepository(db *gorm.DB) AuthorRepository {
	return &authorRepository{DB: db}
}

func (r *authorRepository) GetAuthorStats() ([]map[string]any, error) {
	var results []map[string]any

	err := r.DB.Table("authors").
		Select(`authors.id as author_id, CONCAT(authors.first_name, ' ', authors.last_name) as full_name, COUNT(books.id) as total_books`).
		Joins("LEFT JOIN books ON books.author_id = authors.id").
		Group("authors.id, authors.first_name, authors.last_name").
		Order("total_books DESC").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	return results, nil
}
