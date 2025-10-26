package domain

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	FirstName   string    `gorm:"not null" json:"first_name"`
	LastName    string    `gorm:"not null" json:"last_name"`
	Username    string    `gorm:"not null" json:"username"`
	Email       string    `gorm:"unique;not null" json:"email"`
	Password    string    `gorm:"not null" json:"-"`
	DateOfBirth time.Time `gorm:"not null" json:"date_of_birth"`

	Loans []Loan `gorm:"foreignKey:UserID" json:"loans,omitempty"`
}
