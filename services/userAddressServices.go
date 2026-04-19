package services

import (
	"fazo_api/config"
	"fazo_api/models"
	"fazo_api/schemas"

	"gorm.io/gorm"
)

type UserAddressService interface {
	CreateAddress(address models.UserAdress) error
	GetUserAddresses(ID uint) ([]models.UserAdress, error)
	GetUserAddressByID(addressID, userID uint) (models.UserAdress, error)
	SetAddress(ID, userID uint, data schemas.SchemasAddress) error
	SetAddressFiled(ID, userID uint, fields map[string]interface{}) error
	DeleteAddress(ID, userID uint) error
}

type userAddressService struct{}

func NewUserAddressServices() UserAddressService {
	return &userAddressService{}
}

func (s *userAddressService) CreateAddress(address models.UserAdress) error {
	return config.DB.Create(&address).Error
}

func (s *userAddressService) GetUserAddresses(ID uint) ([]models.UserAdress, error) {
	var address []models.UserAdress
	err := config.DB.Where("user_id = ?", ID).Find(&address).Error
	return address, err
}

func (s *userAddressService) GetUserAddressByID(addressID, userID uint) (models.UserAdress, error) {
	var address models.UserAdress
	err := config.DB.Where("id = ? AND user_id = ?", addressID, userID).First(&address).Error
	return address, err
}

func (s *userAddressService) SetAddress(ID, userID uint, data schemas.SchemasAddress) error {
	updates := map[string]interface{}{
		"phone_number":   data.PhoneNumber,
		"region":         data.Region,
		"city":           data.City,
		"street_address": data.StreetAddress,
	}

	result := config.DB.Model(&models.UserAdress{}).
		Where("id = ? AND user_id = ?", ID, userID).
		Updates(updates)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (s *userAddressService) SetAddressFiled(ID, userID uint, fields map[string]interface{}) error {
	result := config.DB.Model(&models.UserAdress{}).
		Where("id = ? AND user_id = ?", ID, userID).
		Updates(fields)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (s *userAddressService) DeleteAddress(ID, userID uint) error {
	result := config.DB.
		Unscoped().
		Where("id = ? AND user_id = ?", ID, userID).
		Delete(&models.UserAdress{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
