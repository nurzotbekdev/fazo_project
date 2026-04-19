package services

import (
	"fazo_api/config"
	"fazo_api/models"

	"gorm.io/gorm"
)

type BannerService interface {
	CreateBanner(banner models.Banner) error
	GetAllBanner() ([]models.Banner, error)
	SetBannerField(ID uint, fields map[string]interface{}) error
	DeleteBanner(ID uint) error
}

type bannerService struct{}

func NewBannerService() BannerService {
	return &bannerService{}
}

func (s *bannerService) CreateBanner(banner models.Banner) error {
	return config.DB.Create(&banner).Error
}

func (s *bannerService) GetAllBanner() ([]models.Banner, error) {
	var banner []models.Banner
	err := config.DB.
		Order("created_at DESC").
		Where("is_active = ?", true).
		Find(&banner).Error
	return banner, err
}

func (s *bannerService) SetBannerField(ID uint, fields map[string]interface{}) error {
	result := config.DB.
		Model(&models.Banner{}).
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

func (s *bannerService) DeleteBanner(ID uint) error {
	result := config.DB.Unscoped().Where("id = ?", ID).Delete(&models.Banner{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
