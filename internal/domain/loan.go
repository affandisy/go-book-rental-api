package domain

import (
	"time"

	"gorm.io/gorm"
)

type Loan struct {
	gorm.Model
	UserID   uint      `gorm:"not null" json:"user_id"`
	BookID   uint      `gorm:"not null" json:"book_id"`
	LoanDate time.Time `gorm:"not null" json:"loan_date"`
	DueDate  time.Time `gorm:"not null" json:"due_date"`
	Duration int       `gorm:"not null" json:"duration"`

	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Book Book `gorm:"foreignKey:BookID" json:"book,omitempty"`
}
