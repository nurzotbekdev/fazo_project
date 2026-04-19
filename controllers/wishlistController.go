package controllers

import (
	"errors"
	"fazo_api/helper"
	"fazo_api/models"
	"fazo_api/schemas"
	"fazo_api/services"
	"fazo_api/translate"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type WishlistController struct {
	WishlistService services.WishlistService
}

func NewWishlistController(wishlist services.WishlistService) *WishlistController {
	return &WishlistController{WishlistService: wishlist}
}

func (wishlist *WishlistController) Create(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_found"),
		})
		return
	}

	currentUser := user.(models.User)

	var body schemas.SchemasWishlist
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	var wishlistItems []models.WishlistItem
	for _, item := range body.Items {
		wishlistItems = append(wishlistItems, models.WishlistItem{
			VariantID: item.VariantID,
		})
	}

	newWishlist := models.Wishlist{
		UserID: currentUser.ID,
	}

	if err := wishlist.WishlistService.CreateWishlist(newWishlist, wishlistItems); err != nil {
		switch err {
		case services.ErrItemAlreadyInWishlist:
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "item_already_in_wishlist"),
			})
		case services.ProductVariantsNotFound:
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "product_variant_not_found"),
			})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": translate.T(ctx, "server_short"),
			})
		}
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "created_wishlist"),
	})
}

func (wishlist *WishlistController) AllWishlist(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}
	currentUser := user.(models.User)

	wishlists, _, err := wishlist.WishlistService.GetAllWishlist(currentUser.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":  translate.T(ctx, "wishlist_not_found"),
			"detail": err.Error(),
		})
		return
	}

	lang := ctx.DefaultQuery("lang", "en")
	response := make([]gin.H, 0)

	for _, c := range wishlists {
		items := make([]gin.H, 0)
		for _, item := range c.Items {
			var productName string
			if lang == "uz" {
				productName = item.Variant.Product.NameUz
			} else {
				productName = item.Variant.Product.NameEn
			}

			var mainImage string
			for _, img := range item.Variant.Images {
				if img.SortOrder == 1 {
					mainImage = img.Image
					break
				}
			}

			items = append(items, gin.H{
				"id": item.ID,
				"variant": gin.H{
					"price":         item.Variant.Price,
					"compare_price": item.Variant.ComparePrice,
					"discount":      item.Variant.Discount,
					"image":         mainImage,
					"product": gin.H{
						"id":   item.Variant.Product.ID,
						"name": productName,
					},
				},
			})
		}

		response = append(response, gin.H{
			"id":         c.ID,
			"user_id":    c.UserID,
			"items":      items,
			"created_at": c.CreatedAt,
		})
	}

	ctx.JSON(http.StatusOK, response)
}

func (wishlist *WishlistController) RemoveWishlistItem(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}
	currentUser := user.(models.User)

	wishlistItemID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := wishlist.WishlistService.DeleteWishlistItem(currentUser.ID, wishlistItemID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "wishlist_not_found"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "wishlist_delete"),
	})
}
