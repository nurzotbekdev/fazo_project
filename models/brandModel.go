package models

import "gorm.io/gorm"

type Brand struct {
	gorm.Model
	Name string `json:"name" gorm:"size:150"`
	Logo string `json:"logo" gorm:"size:255"`
}
