package models

import "gorm.io/gorm"

type Order struct {
	gorm.Model
	UserID     uint        `json:"user_id"`
	User       User        `json:"user" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	AddressID  uint        `json:"address_id"`
	Address    UserAdress  `json:"user_address" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	TotalPrice float64     `json:"total_price" gorm:"type:decimal(10,2)"`
	Status     string      `json:"status" gorm:"type:varchar(50);default:'pending'"`
	Items      []OrderItem `json:"items" gorm:"foreignKey:OrderID"`
}
