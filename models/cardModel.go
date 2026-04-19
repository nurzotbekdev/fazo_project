package models

import "gorm.io/gorm"

type Card struct {
	gorm.Model
	UserID     uint       `json:"user_id"`
	User       User       `json:"user" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	TotalPrice float64    `json:"total_price" gorm:"type:decimal(10,2)"`
	Items      []CardItem `json:"items" gorm:"foreignKey:CartID"`
}
