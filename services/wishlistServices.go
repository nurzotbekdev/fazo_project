package services

import (
	"errors"
	"fazo_api/config"
	"fazo_api/models"

	"gorm.io/gorm"
)

type WishlistService interface {
	CreateWishlist(wishlist models.Wishlist, wishlistItems []models.WishlistItem) error
	GetAllWishlist(userID uint) ([]models.Wishlist, []models.WishlistItem, error)
	DeleteWishlistItem(userID, wishlistItemID uint) error
}

type wishlistService struct{}

func NewWishlistService() WishlistService {
	return &wishlistService{}
}

var (
	ErrItemAlreadyInWishlist = errors.New("item_already_in_wishlist")
	ProductVariantsNotFound  = errors.New("product_variant_not_found")
)

func (s *wishlistService) CreateWishlist(wishlist models.Wishlist, wishlistItems []models.WishlistItem) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", wishlist.UserID).FirstOrCreate(&wishlist).Error; err != nil {
			return err
		}

		for _, item := range wishlistItems {
			var variant models.ProductVariant
			if err := tx.First(&variant, item.VariantID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ProductVariantsNotFound
				}
				return err
			}

			var existingItem models.WishlistItem
			err := tx.Where("wishlist_id = ? AND variant_id = ?", wishlist.ID, item.VariantID).
				First(&existingItem).Error
			if err == nil {
				return ErrItemAlreadyInWishlist
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}

			item.WishlistID = wishlist.ID
			if err := tx.Create(&item).Error; err != nil {
				return err
			}

			if err := tx.Model(&models.ProductVariant{}).
				Where("id = ?", item.VariantID).
				UpdateColumn("wishlist_count", gorm.Expr("wishlist_count + ?", 1)).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (s *wishlistService) GetAllWishlist(userID uint) ([]models.Wishlist, []models.WishlistItem, error) {
	var wishlists []models.Wishlist

	err := config.DB.
		Where("user_id = ?", userID).
		Preload("Items.Variant.Product").
		Preload("Items.Variant.Images").
		Find(&wishlists).Error
	if err != nil {
		return nil, nil, err
	}

	var allWishlistItems []models.WishlistItem
	for _, wishlist := range wishlists {
		allWishlistItems = append(allWishlistItems, wishlist.Items...)
	}

	if len(wishlists) == 0 {
		return nil, nil, errors.New("wishlist_not_found")
	}

	return wishlists, allWishlistItems, nil
}

func (s *wishlistService) DeleteWishlistItem(userID, wishlistItemID uint) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		var item models.WishlistItem
		if err := tx.
			Joins("JOIN wishlists ON wishlists.id = wishlist_items.wishlist_id").
			Where("wishlist_items.id = ? AND wishlists.user_id = ?", wishlistItemID, userID).
			First(&item).Error; err != nil {
			return err
		}

		if err := tx.Unscoped().Delete(&item).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.ProductVariant{}).
			Where("id =?", item.VariantID).
			UpdateColumn("wishlist_count", gorm.Expr("GREATEST(wishlist_count - 1, 0)")).
			Error; err != nil {
			return err
		}

		var wishlist models.Wishlist
		if err := tx.Preload("Items").First(&wishlist, item.WishlistID).Error; err != nil {
			return err
		}

		if len(wishlist.Items) == 0 {
			return tx.Unscoped().Delete(&wishlist).Error
		}

		return nil
	})
}
