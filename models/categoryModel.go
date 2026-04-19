package models

import "gorm.io/gorm"

type Category struct {
	gorm.Model
	NameUz string `json:"name_uz" gorm:"size:150;not null"`
	NameEn string `json:"name_en" gorm:"size:150;not null"`
	Image  string `json:"image" gorm:"size:255"`
}
