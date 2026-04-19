package services

import (
	"fazo_api/config"
	"fazo_api/models"

	"gorm.io/gorm"
)

type CategoryService interface {
	CreateCategory(category models.Category) error
	GetAllCategory() ([]models.Category, error)
	GetCategoryById(ID uint) (models.Category, error)
	SetCategory(ID uint, nameUz, nameEn, image string) error
	SetCategoryField(ID uint, fields map[string]interface{}) error
	DeleteCategory(ID uint) error
}

type categoryService struct{}

func NewCategoryService() CategoryService {
	return &categoryService{}
}

func (s *categoryService) CreateCategory(category models.Category) error {
	return config.DB.Create(&category).Error
}

func (s *categoryService) GetAllCategory() ([]models.Category, error) {
	var category []models.Category
	if err := config.DB.Find(&category).Error; err != nil {
		return nil, err
	}
	return category, nil
}

func (s *categoryService) GetCategoryById(ID uint) (models.Category, error) {
	var category models.Category
	err := config.DB.Where("id = ?", ID).First(&category).Error
	return category, err
}

func (s *categoryService) SetCategory(ID uint, nameUz, nameEn, image string) error {
	var category models.Category

	if err := config.DB.First(&category, ID).Error; err != nil {
		return err
	}
	category.NameUz = nameUz
	category.NameEn = nameEn
	category.Image = image

	return config.DB.Save(&category).Error
}

func (s *categoryService) SetCategoryField(ID uint, fields map[string]interface{}) error {
	result := config.DB.Model(&models.Category{}).Where("id = ?", ID).Updates(fields)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (s *categoryService) DeleteCategory(ID uint) error {
	result := config.DB.Unscoped().Where("id = ?", ID).Delete(&models.Category{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
