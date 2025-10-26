package domain

import "gorm.io/gorm"

type Book struct {
	gorm.Model
	Title             string `gorm:"not null" json:"title"`
	Description       string `gorm:"type:text;not null" json:"description"`
	MinAgeRestriction int    `gorm:"not null;default:0" json:"min_age_restriction"`
	CoverURL          string `gorm:"not null" json:"cover_url"`
	AuthorID          uint   `gorm:"not null" json:"author_id"`

	Author Author  `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Genres []Genre `gorm:"many2many:book_genres" json:"genres,omitempty"`
	Loans  []Loan  `gorm:"foreignKey:BookID" json:"loans,omitempty"`
}
