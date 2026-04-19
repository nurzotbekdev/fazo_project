package controllers

import (
	"errors"
	"fazo_api/config"
	"fazo_api/helper"
	"fazo_api/models"
	"fazo_api/schemas"
	"fazo_api/services"
	"fazo_api/translate"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CartController struct {
	CartService services.CartService
}

func NewCartController(cart services.CartService) *CartController {
	return &CartController{CartService: cart}
}

func (cart *CartController) Create(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}

	currentUser := user.(models.User)

	var body schemas.SchemasCart
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  translate.T(ctx, "invalid_request"),
			"detail": err.Error(),
		})
		return
	}

	var cartItems []models.CardItem
	var cartTotal float64 = 0

	for _, item := range body.Items {
		var variant models.ProductVariant
		if err := config.DB.First(&variant, item.VariantID).Error; err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "product_variant_not_found",
			})
			return
		}

		itemTotal := float64(item.Quantity) * variant.ComparePrice
		cartItem := models.CardItem{
			VariantID:  variant.ID,
			Quantity:   item.Quantity,
			TotalPrice: itemTotal,
		}
		cartItems = append(cartItems, cartItem)
		cartTotal += itemTotal
	}

	newCart := models.Card{
		UserID:     currentUser.ID,
		TotalPrice: cartTotal,
	}

	if err := cart.CartService.CreateCart(newCart, cartItems); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":  translate.T(ctx, "server_short"),
			"detail": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "created_cart"),
	})

}

func (cart *CartController) AllCard(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}
	currentUser := user.(models.User)

	carts, _, err := cart.CartService.GetAllCart(currentUser.ID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error":  translate.T(ctx, "cart_not_found"),
			"detail": err.Error(),
		})
		return
	}

	lang := ctx.DefaultQuery("lang", "en")
	response := make([]gin.H, 0)

	for _, c := range carts {
		items := make([]gin.H, 0)
		for _, item := range c.Items {
			var productName, productDescription string
			if lang == "uz" {
				productName = item.Variant.Product.NameUz
				productDescription = item.Variant.Product.DescriptionUz
			} else {
				productName = item.Variant.Product.NameEn
				productDescription = item.Variant.Product.DescriptionEn
			}

			var mainImage string
			for _, img := range item.Variant.Images {
				if img.SortOrder == 1 {
					mainImage = img.Image
					break
				}
			}

			items = append(items, gin.H{
				"id":          item.ID,
				"variant_id":  item.VariantID,
				"quantity":    item.Quantity,
				"total_price": item.TotalPrice,
				"variant": gin.H{
					"price":         item.Variant.Price,
					"compare_price": item.Variant.ComparePrice,
					"discount":      item.Variant.Discount,
					"image":         mainImage,
					"product": gin.H{
						"id":          item.Variant.Product.ID,
						"name":        productName,
						"description": productDescription,
					},
				},
			})
		}

		response = append(response, gin.H{
			"id":          c.ID,
			"user_id":     c.UserID,
			"total_price": c.TotalPrice,
			"items":       items,
			"created_at":  c.CreatedAt,
			"updated_at":  c.UpdatedAt,
		})
	}

	ctx.JSON(http.StatusOK, response)

}

func (cart *CartController) UpdateCardItem(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}
	currentUser := user.(models.User)

	cartItemID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	var body schemas.SchemasQuantity
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  translate.T(ctx, "invalid_request"),
			"detail": err.Error(),
		})
		return
	}

	if err := cart.CartService.SetCartItem(currentUser.ID, cartItemID, body.Quantity); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "cart_not_found"),
			})
			return
		}

		if errors.Is(err, services.ProductVariantNotFound) {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "product_variant_not_found"),
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":  translate.T(ctx, "failed_cart_item"),
			"detail": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "cart_updated"),
	})
}

func (cart *CartController) RemoveCartItem(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}
	currentUser := user.(models.User)

	cartItemID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := cart.CartService.DeleteCartItem(currentUser.ID, cartItemID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "cart_not_found"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "cart_delete"),
	})
}
