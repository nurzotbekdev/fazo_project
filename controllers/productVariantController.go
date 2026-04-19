package controllers

import (
	"errors"
	"fazo_api/helper"
	"fazo_api/models"
	"fazo_api/schemas"
	"fazo_api/services"
	"fazo_api/translate"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProductVariantController struct {
	ProductVariantService services.ProductVariantService
}

func NewProductVariantController(variant services.ProductVariantService) *ProductVariantController {
	return &ProductVariantController{ProductVariantService: variant}
}

func (variant *ProductVariantController) Create(ctx *gin.Context) {
	var body schemas.SchemasProductVariant

	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	comparePrice := body.Price - (body.Price * body.Discount / 100)

	newVariant := models.ProductVariant{
		ProductID:     body.ProductID,
		Price:         body.Price,
		Discount:      body.Discount,
		ComparePrice:  comparePrice,
		Quantity:      body.Quantity,
		CartCount:     0,
		WishlistCount: 0,
		OrderCount:    0,
		Options:       body.Options,
	}

	if err := variant.ProductVariantService.CreateProductVariant(newVariant); err != nil {
		if errors.Is(err, services.ErrProductNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "product_not_found"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "failed_variant"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "variant_created"),
	})
}

func (variant *ProductVariantController) AllProductVariant(ctx *gin.Context) {
	variants, err := variant.ProductVariantService.GetAllProductVariant()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	if len(variants) == 0 {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "variant_not_found"),
		})
		return
	}

	lang := ctx.DefaultQuery("lang", "en")
	response := make([]gin.H, 0)

	for _, row := range variants {
		var brand gin.H
		if row.Product.Brand.ID != 0 {
			brand = gin.H{
				"id":   row.Product.Brand.ID,
				"name": row.Product.Brand.Name,
				"logo": row.Product.Brand.Logo,
			}
		}

		var category gin.H
		if row.Product.Category.ID != 0 {
			category = gin.H{
				"id":    row.Product.Category.ID,
				"name":  helper.GetName(lang, row.Product.Category.NameUz, row.Product.Category.NameEn),
				"image": row.Product.Category.Image,
			}
		}

		images := make([]gin.H, 0)
		for _, img := range row.Images {
			images = append(images, gin.H{
				"id":         img.ID,
				"image":      img.Image,
				"sort_order": img.SortOrder,
			})
		}

		response = append(response, gin.H{
			"id":             row.ID,
			"price":          row.Price,
			"discount":       row.Discount,
			"compare_price":  row.ComparePrice,
			"quantity":       row.Quantity,
			"cart_count":     row.CartCount,
			"wishlist_count": row.WishlistCount,
			"order_count":    row.OrderCount,
			"options":        row.Options,

			"product": gin.H{
				"id":          row.Product.ID,
				"name":        helper.GetName(lang, row.Product.NameUz, row.Product.NameEn),
				"description": helper.GetName(lang, row.Product.DescriptionUz, row.Product.DescriptionEn),
			},

			"brand":    brand,
			"category": category,
			"images":   images,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}

func (variant *ProductVariantController) Detail(ctx *gin.Context) {
	variantID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	lang := ctx.DefaultQuery("lang", "en")
	row, err := variant.ProductVariantService.GetProductVariantById(variantID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "variant_not_found"),
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	var brand gin.H
	if row.Product.Brand.ID != 0 {
		brand = gin.H{
			"id":   row.Product.Brand.ID,
			"name": row.Product.Brand.Name,
			"logo": row.Product.Brand.Logo,
		}
	}

	var category gin.H
	if row.Product.Category.ID != 0 {
		category = gin.H{
			"id":    row.Product.Category.ID,
			"name":  helper.GetName(lang, row.Product.Category.NameUz, row.Product.Category.NameEn),
			"image": row.Product.Category.Image,
		}
	}

	images := make([]gin.H, 0)
	for _, img := range row.Images {
		images = append(images, gin.H{
			"id":         img.ID,
			"image":      img.Image,
			"sort_order": img.SortOrder,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"id":             row.ID,
		"price":          row.Price,
		"discount":       row.Discount,
		"compare_price":  row.ComparePrice,
		"quantity":       row.Quantity,
		"cart_count":     row.CartCount,
		"wishlist_count": row.WishlistCount,
		"order_count":    row.OrderCount,
		"options":        row.Options,

		"product": gin.H{
			"id":          row.Product.ID,
			"name":        helper.GetName(lang, row.Product.NameUz, row.Product.NameEn),
			"description": helper.GetName(lang, row.Product.DescriptionUz, row.Product.DescriptionEn),
		},

		"brand":    brand,
		"category": category,
		"images":   images,
	})

}

func (variant *ProductVariantController) UpdatedProductVariant(ctx *gin.Context) {
	variantID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	var body schemas.SchemasProductVariant
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	if err := variant.ProductVariantService.SetProductVariant(variantID, body); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "variant_not_found"),
			})
			return
		}

		if errors.Is(err, services.ErrProductNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "product_not_found"),
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "variant_updated"),
	})
}

func (variant *ProductVariantController) UpdatedProductVariantField(ctx *gin.Context) {
	variantID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	var fields map[string]interface{}
	if err := ctx.ShouldBindJSON(&fields); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	allowed := map[string]bool{
		"product_id": true,
		"price":      true,
		"discount":   true,
		"quantity":   true,
		"options":    true,
	}

	safeFields := make(map[string]interface{})
	for key, value := range fields {
		if allowed[key] {
			safeFields[key] = value
		}
	}

	if err := variant.ProductVariantService.SetProductVariantField(variantID, safeFields); err != nil {
		switch {
		case errors.Is(err, services.ErrProductNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": translate.T(ctx, "product_not_found")})
			return
		case errors.Is(err, gorm.ErrRecordNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": translate.T(ctx, "variant_not_found")})
			return
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": translate.T(ctx, "failed_variant")})
			return
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "variant_updated"),
	})
}

func (variant *ProductVariantController) RemoveProductVariant(ctx *gin.Context) {
	variantID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := variant.ProductVariantService.DeleteProductVariant(variantID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "variant_not_found"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "variant_delete"),
	})
}

func (variant *ProductVariantController) ProductVariantSearch(ctx *gin.Context) {
	search := ctx.Query("q")
	minPriceStr := ctx.Query("min_price")
	maxPriceStr := ctx.Query("max_price")
	categoryIDStr := ctx.Query("category_id")
	brandIDStr := ctx.Query("brand_id")
	sortBy := ctx.DefaultQuery("sort_by", "created_at")
	order := ctx.DefaultQuery("order", "desc")
	pageStr := ctx.DefaultQuery("page", "1")
	limitStr := ctx.DefaultQuery("limit", "20")

	minPrice, _ := strconv.ParseFloat(minPriceStr, 64)
	maxPrice, _ := strconv.ParseFloat(maxPriceStr, 64)
	categoryID, _ := strconv.ParseUint(categoryIDStr, 10, 32)
	brandID, _ := strconv.ParseUint(brandIDStr, 10, 32)
	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)

	variants, err := variant.ProductVariantService.GetProductVariantSearch(
		search,
		minPrice,
		maxPrice,
		uint(categoryID),
		uint(brandID),
		sortBy,
		order,
		page,
		limit,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	if len(variants) == 0 {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "variant_not_found"),
		})

	}

	lang := ctx.DefaultQuery("lang", "en")
	response := make([]gin.H, 0)

	for _, row := range variants {
		var brand gin.H
		if row.Product.Brand.ID != 0 {
			brand = gin.H{
				"id":   row.Product.Brand.ID,
				"name": row.Product.Brand.Name,
				"logo": row.Product.Brand.Logo,
			}
		}

		var category gin.H
		if row.Product.Category.ID != 0 {
			category = gin.H{
				"id":    row.Product.Category.ID,
				"name":  helper.GetName(lang, row.Product.Category.NameUz, row.Product.Category.NameEn),
				"image": row.Product.Category.Image,
			}
		}

		images := make([]gin.H, 0)
		for _, img := range row.Images {
			images = append(images, gin.H{
				"id":         img.ID,
				"image":      img.Image,
				"sort_order": img.SortOrder,
			})
		}

		response = append(response, gin.H{
			"id":             row.ID,
			"price":          row.Price,
			"discount":       row.Discount,
			"compare_price":  row.ComparePrice,
			"quantity":       row.Quantity,
			"cart_count":     row.CartCount,
			"wishlist_count": row.WishlistCount,
			"order_count":    row.OrderCount,
			"options":        row.Options,

			"product": gin.H{
				"id":          row.Product.ID,
				"name":        helper.GetName(lang, row.Product.NameUz, row.Product.NameEn),
				"description": helper.GetName(lang, row.Product.DescriptionUz, row.Product.DescriptionEn),
			},

			"brand":    brand,
			"category": category,
			"images":   images,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": len(response),
		},
	})
}
