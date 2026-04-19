package models

import "gorm.io/gorm"

type Banner struct {
	gorm.Model
	TitleUz       string `json:"title_uz" gorm:"size:150;not null"`
	TitleEn       string `json:"title_en" gorm:"size:150;not null"`
	DescriptionEn string `json:"description_en" gorm:"type:text"`
	DescriptionUz string `json:"description_uz" gorm:"type:text"`
	Image         string `json:"image" gorm:"size:255"`
	IsActive      bool   `json:"is_active" gorm:"default:true"`
}
