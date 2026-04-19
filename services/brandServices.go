package services

import (
	"fazo_api/config"
	"fazo_api/models"

	"gorm.io/gorm"
)

type BrandService interface {
	CreateBrand(brand models.Brand) error
	GetAllBrand() ([]models.Brand, error)
	GetBrandById(ID uint) (models.Brand, error)
	SetBrand(ID uint, name string, logo string) error
	SetBrandField(ID uint, fields map[string]interface{}) error
	DeleteBrand(ID uint) error
}

type brandService struct{}

func NewBrandService() BrandService {
	return &brandService{}
}

func (s *brandService) CreateBrand(brand models.Brand) error {
	return config.DB.Create(&brand).Error
}

func (s *brandService) GetAllBrand() ([]models.Brand, error) {
	var brand []models.Brand
	if err := config.DB.Find(&brand).Error; err != nil {
		return nil, err
	}
	return brand, nil
}

func (s *brandService) GetBrandById(ID uint) (models.Brand, error) {
	var brand models.Brand
	err := config.DB.Where("id = ?", ID).First(&brand).Error
	return brand, err
}

func (s *brandService) SetBrand(id uint, name string, logo string) error {
	var brand models.Brand

	if err := config.DB.First(&brand, id).Error; err != nil {
		return err
	}

	brand.Name = name
	brand.Logo = logo

	return config.DB.Save(&brand).Error
}

func (s *brandService) SetBrandField(ID uint, fields map[string]interface{}) error {
	result := config.DB.
		Model(&models.Brand{}).
		Where("id = ?", ID).
		Updates(fields)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (s *brandService) DeleteBrand(ID uint) error {
	result := config.DB.Unscoped().Where("id = ?", ID).Delete(&models.Brand{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
