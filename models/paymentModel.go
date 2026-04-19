package models

import "gorm.io/gorm"

type Payment struct {
	gorm.Model
	UserID        uint    `json:"user_id" gorm:"index"`
	User          User    `json:"user" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	OrderID       uint    `json:"order_id" gorm:"index"`
	Order         Order   `json:"order" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Method        string  `json:"method" gorm:"size:40;not null"`
	Status        string  `json:"status" gorm:"size:30;default:'pending'"`
	Amount        float64 `json:"amount" gorm:"type:decimal(10,2);not null"`
	TransactionID string  `json:"transaction_id" gorm:"size:100;uniqueIndex"`
}
