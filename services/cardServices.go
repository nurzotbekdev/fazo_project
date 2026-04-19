package services

import (
	"errors"
	"fazo_api/config"
	"fazo_api/models"

	"gorm.io/gorm"
)

type CartService interface {
	CreateCart(cart models.Card, cartItems []models.CardItem) error
	GetAllCart(userID uint) ([]models.Card, []models.CardItem, error)
	SetCartItem(userID uint, cartItemID uint, quantity uint) error
	DeleteCartItem(userID, cartItemID uint) error
}

type cartService struct{}

func NewCartService() CartService {
	return &cartService{}
}

var (
	ProductVariantNotFound = errors.New("product_variant_not_found")
)

func (s *cartService) CreateCart(cart models.Card, cartItems []models.CardItem) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range cartItems {
			var variant models.ProductVariant
			if err := tx.First(&variant, item.VariantID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ProductVariantNotFound
				}
				return err
			}
		}

		if err := tx.Create(&cart).Error; err != nil {
			return err
		}

		for i := range cartItems {
			cartItems[i].CartID = cart.ID
			if err := tx.Create(&cartItems[i]).Error; err != nil {
				return err
			}

			if err := tx.Model(&models.ProductVariant{}).
				Where("id = ?", cartItems[i].VariantID).
				UpdateColumn("cart_count", gorm.Expr("cart_count + ?", 1)).
				Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (s *cartService) GetAllCart(userID uint) ([]models.Card, []models.CardItem, error) {
	var carts []models.Card

	err := config.DB.
		Where("user_id = ?", userID).
		Preload("Items.Variant.Product").
		Preload("Items.Variant.Images").
		Find(&carts).Error
	if err != nil {
		return nil, nil, err
	}

	var allItems []models.CardItem
	for _, cart := range carts {
		allItems = append(allItems, cart.Items...)
	}

	if len(carts) == 0 {
		return nil, nil, errors.New("cart_not_found")
	}

	return carts, allItems, nil
}

func (s *cartService) SetCartItem(userID uint, cartItemID uint, quantity uint) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		var item models.CardItem

		if err := tx.
			Preload("Variant").
			Joins("JOIN cards ON cards.id = card_items.cart_id").
			Where("card_items.id = ? AND cards.user_id = ?", cartItemID, userID).
			First(&item).Error; err != nil {
			return err
		}

		if quantity == 0 {
			return tx.Delete(&item).Error
		}

		item.Quantity = quantity
		item.TotalPrice = float64(quantity) * item.Variant.ComparePrice

		if err := tx.Save(&item).Error; err != nil {
			return err
		}

		var cart models.Card
		if err := tx.Preload("Items").First(&cart, item.CartID).Error; err != nil {
			return err
		}

		var total float64
		for _, i := range cart.Items {
			total += i.TotalPrice
		}
		cart.TotalPrice = total

		return tx.Save(&cart).Error
	})
}

func (s *cartService) DeleteCartItem(userID, cartItemID uint) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		var item models.CardItem
		if err := tx.
			Joins("JOIN cards ON cards.id = card_items.cart_id").
			Where("card_items.id = ? AND cards.user_id = ?", cartItemID, userID).
			First(&item).Error; err != nil {
			return err
		}

		if err := tx.Unscoped().Delete(&item).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.ProductVariant{}).
			Where("id =?", item.VariantID).
			UpdateColumn("cart_count", gorm.Expr("GREATEST(cart_count - 1, 0)")).
			Error; err != nil {
			return err
		}

		var cart models.Card
		if err := tx.Preload("Items").First(&cart, item.CartID).Error; err != nil {
			return err
		}

		if len(cart.Items) == 0 {
			return tx.Unscoped().Delete(&cart).Error
		}

		var total float64
		for _, i := range cart.Items {
			total += i.TotalPrice
		}
		cart.TotalPrice = total

		return tx.Save(&cart).Error
	})
}
