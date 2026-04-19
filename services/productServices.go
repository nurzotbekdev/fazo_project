package services

import (
	"errors"
	"fazo_api/config"
	"fazo_api/models"
	"fazo_api/schemas"

	"gorm.io/gorm"
)

type ProductService interface {
	CreateProduct(product models.Product) error
	GetAllProduct() ([]models.Product, error)
	GetProductById(ID uint) (models.Product, error)
	SetProduct(ID uint, data schemas.SchemasProduct) error
	SetProductField(ID uint, fields map[string]interface{}) error
	DeleteProduct(ID uint) error
}

type productService struct{}

func NewProductService() ProductService {
	return &productService{}
}

var (
	ErrBrandNotFound    = errors.New("brand_not_found")
	ErrCategoryNotFound = errors.New("category_not_found")
)

func (s *productService) CreateProduct(product models.Product) error {
	var brand models.Brand
	if err := config.DB.First(&brand, product.BrandID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrBrandNotFound
		}
		return err
	}

	var category models.Category
	if err := config.DB.First(&category, product.CategoryID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCategoryNotFound
		}
		return err
	}

	return config.DB.Create(&product).Error
}

func (s *productService) GetAllProduct() ([]models.Product, error) {
	var products []models.Product

	err := config.DB.
		Preload("Brand").
		Preload("Category").
		Find(&products).Error

	if err != nil {
		return nil, err
	}

	return products, nil
}

func (s *productService) GetProductById(ID uint) (models.Product, error) {
	var product models.Product

	err := config.DB.
		Preload("Brand").
		Preload("Category").
		Where("id = ?", ID).
		First(&product).Error

	return product, err
}

func (s *productService) SetProduct(ID uint, data schemas.SchemasProduct) error {
	var brand models.Brand
	if err := config.DB.First(&brand, data.BrandID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrBrandNotFound
		}
		return err
	}

	var category models.Category
	if err := config.DB.First(&category, data.CategoryID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCategoryNotFound
		}
		return err
	}

	updates := map[string]interface{}{
		"brand_id":       data.BrandID,
		"category_id":    data.CategoryID,
		"name_en":        data.NameEn,
		"name_uz":        data.NameUz,
		"description_en": data.DescriptionEn,
		"description_uz": data.DescriptionUz,
	}

	result := config.DB.Model(&models.Product{}).Where("id = ?", ID).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (s *productService) SetProductField(ID uint, fields map[string]interface{}) error {
	if brandID, ok := fields["brand_id"].(uint); ok {
		var brand models.Brand
		if err := config.DB.First(&brand, brandID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrBrandNotFound
			}
			return err
		}
	}

	if categoryID, ok := fields["category_id"].(uint); ok {
		var category models.Category
		if err := config.DB.First(&category, categoryID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrCategoryNotFound
			}
			return err
		}
	}

	result := config.DB.Model(&models.Product{}).Where("id = ?", ID).Updates(fields)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (s *productService) DeleteProduct(ID uint) error {
	result := config.DB.Unscoped().Where("id = ?", ID).Delete(&models.Product{})
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
