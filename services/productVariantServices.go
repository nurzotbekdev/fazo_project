package services

import (
	"errors"
	"fazo_api/config"
	"fazo_api/models"
	"fazo_api/schemas"
	"fmt"

	"gorm.io/gorm"
)

type ProductVariantService interface {
	CreateProductVariant(variant models.ProductVariant) error
	GetAllProductVariant() ([]models.ProductVariant, error)
	GetProductVariantById(ID uint) (models.ProductVariant, error)
	SetProductVariant(ID uint, data schemas.SchemasProductVariant) error
	SetProductVariantField(ID uint, fields map[string]interface{}) error
	DeleteProductVariant(ID uint) error
	GetProductVariantSearch(search string, minPrice, maxPrice float64, categoryID, brandID uint, sortBy, order string, page, limit int) ([]models.ProductVariant, error)
}

type productVariantService struct{}

func NewProductVariantService() ProductVariantService {
	return &productVariantService{}
}

var (
	ErrProductNotFound = errors.New("product_not_found")
)

func (s *productVariantService) CreateProductVariant(variant models.ProductVariant) error {
	var product models.Product
	if err := config.DB.First(&product, variant.ProductID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProductNotFound
		}
		return err
	}

	return config.DB.Create(&variant).Error
}

func (s *productVariantService) GetAllProductVariant() ([]models.ProductVariant, error) {
	var variants []models.ProductVariant

	err := config.DB.
		Preload("Product").
		Preload("Product.Brand").
		Preload("Product.Category").
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order asc")
		}).
		Find(&variants).Error

	if err != nil {
		return nil, err
	}
	return variants, nil
}

func (s *productVariantService) GetProductVariantById(ID uint) (models.ProductVariant, error) {
	var variant models.ProductVariant

	err := config.DB.
		Preload("Product").
		Preload("Product.Brand").
		Preload("Product.Category").
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC")
		}).
		Where("id = ?", ID).
		First(&variant).Error

	return variant, err
}

func (s *productVariantService) SetProductVariant(ID uint, data schemas.SchemasProductVariant) error {
	updates := map[string]interface{}{}

	if data.ProductID != 0 {
		var product models.Product
		if err := config.DB.First(&product, data.ProductID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrProductNotFound
			}
			return err
		}
		updates["product_id"] = data.ProductID
	}

	if data.Price > 0 {
		updates["price"] = data.Price

		if data.Discount >= 0 {
			updates["discount"] = data.Discount
			updates["compare_price"] =
				data.Price - (data.Price * data.Discount / 100)
		}
	}

	updates["quantity"] = data.Quantity

	if data.Options != nil {
		updates["options"] = data.Options
	}

	result := config.DB.
		Model(&models.ProductVariant{}).
		Where("id = ?", ID).
		Updates(updates)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (s *productVariantService) SetProductVariantField(ID uint, fields map[string]interface{}) error {
	var variant models.ProductVariant
	if err := config.DB.First(&variant, ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return gorm.ErrRecordNotFound
		}
		return err
	}

	if productID, ok := fields["product_id"].(uint); ok {
		var product models.Product
		if err := config.DB.First(&product, productID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrProductNotFound
			}
			return err
		}
	}

	price, hasPrice := fields["price"].(float64)
	discount, hasDiscount := fields["discount"].(float64)

	if hasPrice {
		variant.Price = price
	}
	if hasDiscount {
		variant.Discount = discount
	}

	if hasPrice || hasDiscount {
		variant.ComparePrice = variant.Price - variant.Discount
		fields["compare_price"] = variant.ComparePrice
	}

	result := config.DB.Model(&models.ProductVariant{}).Where("id = ?", ID).Updates(fields)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (s *productVariantService) DeleteProductVariant(ID uint) error {
	result := config.DB.Unscoped().Where("id = ?", ID).Delete(&models.ProductVariant{})
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (s *productVariantService) GetProductVariantSearch(
	search string,
	minPrice, maxPrice float64,
	categoryID, brandID uint,
	sortBy, order string,
	page, limit int,
) ([]models.ProductVariant, error) {
	var variants []models.ProductVariant

	db := config.DB.Model(&models.ProductVariant{}).
		Preload("Product").
		Preload("Product.Brand").
		Preload("Product.Category").
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC")
		})

	if search != "" {
		db = db.Joins("JOIN products ON products.id = product_variants.product_id").
			Where("products.name ILIKE ?", "%"+search+"%")
	}

	if categoryID > 0 || brandID > 0 {
		db = db.Joins("JOIN products ON products.id = product_variants.product_id")

		if categoryID > 0 {
			db = db.Where("products.category_id = ?", categoryID)
		}

		if brandID > 0 {
			db = db.Where("products.brand_id = ?", brandID)
		}
	}

	if minPrice > 0 {
		db = db.Where("compare_price >= ?", minPrice)
	}
	if maxPrice > 0 {
		db = db.Where("compare_price <= ?", maxPrice)
	}

	if sortBy != "" && order != "" {
		db = db.Order(fmt.Sprintf("%s %s", sortBy, order))
	}

	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	offset := (page - 1) * limit
	db = db.Offset(offset).Limit(limit)

	err := db.Find(&variants).Error
	if err != nil {
		return nil, err
	}

	return variants, nil
}
