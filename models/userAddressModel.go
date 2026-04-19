package models

import "gorm.io/gorm"

type UserAdress struct {
	gorm.Model
	UserID        uint   `json:"user_id"`
	User          User   `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	PhoneNumber   string `json:"phone_number" gorm:"size:50"`
	Region        string `json:"region" gorm:"size:90"`
	City          string `json:"city" gorm:"size:120"`
	StreetAddress string `json:"street_address" gorm:"text"`
}
                                                                       