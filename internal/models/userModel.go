package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name    string `gorm:"size:100;not null"`
	Surname string `gorm:"size:100;not null"`
	Email   string `gorm:"size:255;uniqueIndex;not null"`
	Age     uint8  `gorm:"not null"`
	Address string `gorm:"size:100;not null"`
}
