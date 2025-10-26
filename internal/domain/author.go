package domain

import "gorm.io/gorm"

type Author struct {
	gorm.Model
	FirstName string `gorm:"not null" json:"first_name"`
	LastName  string `gorm:"not null" json:"last_name"`
	Bio       string `gorm:"type:text" json:"bio"`

	Books []Book `gorm:"foreignKey:AuthorID" json:"books,omitempty"`
}
