package domain

import "gorm.io/gorm"

type Genre struct {
	gorm.Model
	Name        string `gorm:"unique;not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`

	Books []Book `gorm:"many2many:book_genres;" json:"books,omitempty"`
}
