package services

import (
	"errors"
	"fazo_api/config"
	"fazo_api/models"
	"os"

	"gorm.io/gorm"
)

type ProductImageService interface {
	CreateProductImage(image models.ProductImage) error
	GetAllProductImage() ([]models.ProductImage, error)
	GetProductImageById(ID uint) (models.ProductImage, error)
	SetProductImage(ID, productVariantID uint, image string) error
	DeleteProductImage(ID uint) error
}

type productImageService struct{}

func NewProductImageService() ProductImageService {
	return &productImageService{}
}

var ErrProductVariantNotFound = errors.New("product_variant_not_found")

func (s *productImageService) CreateProductImage(image models.ProductImage) error {
	var variant models.ProductVariant
	if err := config.DB.First(&variant, image.ProductVariantID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProductVariantNotFound
		}
		return err
	}

	var lastImage models.ProductImage
	err := config.DB.
		Where("product_variant_id = ?", image.ProductVariantID).
		Order("sort_order desc").
		First(&lastImage).Error

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	if lastImage.ID != 0 {
		image.SortOrder = lastImage.SortOrder + 1
	} else {
		image.SortOrder = 1
	}

	return config.DB.Create(&image).Error
}

func (s *productImageService) GetAllProductImage() ([]models.ProductImage, error) {
	var productImage []models.ProductImage
	if err := config.DB.Find(&productImage).Error; err != nil {
		return nil, err
	}
	return productImage, nil
}

func (s *productImageService) GetProductImageById(ID uint) (models.ProductImage, error) {
	var productImage models.ProductImage
	err := config.DB.Where("id = ?", ID).First(&productImage).Error
	return productImage, err
}

func (s *productImageService) SetProductImage(ID uint, productVariantID uint, newImagePath string) error {
	var productImage models.ProductImage
	if err := config.DB.First(&productImage, ID).Error; err != nil {
		return err
	}

	var variant models.ProductVariant
	if err := config.DB.First(&variant, productVariantID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProductVariantNotFound
		}
		return err
	}

	if productImage.Image != "" {
		_ = os.Remove(productImage.Image)
	}

	productImage.ProductVariantID = productVariantID
	productImage.Image = newImagePath

	return config.DB.Save(&productImage).Error
}

func (s *productImageService) DeleteProductImage(ID uint) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {

		var image models.ProductImage
		if err := tx.First(&image, ID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return gorm.ErrRecordNotFound
			}
			return err
		}

		variantID := image.ProductVariantID
		sortOrder := image.SortOrder

		if err := tx.Unscoped().Delete(&models.ProductImage{}, ID).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.ProductImage{}).
			Where(
				"product_variant_id = ? AND sort_order > ?",
				variantID,
				sortOrder,
			).
			Update("sort_order", gorm.Expr("sort_order - 1")).Error; err != nil {
			return err
		}

		return nil
	})
}
