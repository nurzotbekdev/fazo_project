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

type ProductController struct {
	ProductService services.ProductService
}

func NewProductController(product services.ProductService) *ProductController {
	return &ProductController{ProductService: product}
}

func (product *ProductController) Create(ctx *gin.Context) {
	var body schemas.SchemasProduct

	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	newProduct := models.Product{
		BrandID:       body.BrandID,
		CategoryID:    body.CategoryID,
		NameEn:        body.NameEn,
		NameUz:        body.NameUz,
		DescriptionEn: body.DescriptionEn,
		DescriptionUz: body.DescriptionUz,
	}

	if err := product.ProductService.CreateProduct(newProduct); err != nil {
		if errors.Is(err, services.ErrBrandNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "brand_not_found"),
			})
			return
		}

		if errors.Is(err, services.ErrCategoryNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "category_not_found"),
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "failed_product"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "product_created"),
	})
}

func (product *ProductController) AllProduct(ctx *gin.Context) {
	products, err := product.ProductService.GetAllProduct()
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "product_not_found"),
		})
		return
	}

	lang := ctx.DefaultQuery("lang", "en")
	response := make([]gin.H, 0)

	for _, row := range products {
		response = append(response, gin.H{
			"id":          row.ID,
			"name":        helper.GetName(lang, row.NameUz, row.NameEn),
			"description": helper.GetName(lang, row.DescriptionUz, row.DescriptionEn),
			"brand": gin.H{
				"id":   row.Brand.ID,
				"name": row.Brand.Name,
				"logo": row.Brand.Logo,
			},
			"category": gin.H{
				"id":    row.Category.ID,
				"name":  helper.GetName(lang, row.Category.NameUz, row.Category.NameEn),
				"image": row.Category.Image,
			},
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}

func (product *ProductController) Detail(ctx *gin.Context) {
	productID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	lang := ctx.DefaultQuery("lang", "en")
	row, err := product.ProductService.GetProductById(productID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "product_not_found"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"id":          row.ID,
		"name":        helper.GetName(lang, row.NameUz, row.NameEn),
		"description": helper.GetName(lang, row.DescriptionUz, row.DescriptionEn),
		"brand": gin.H{
			"id":   row.Brand.ID,
			"name": row.Brand.Name,
			"logo": row.Brand.Logo,
		},
		"category": gin.H{
			"id":    row.Category.ID,
			"name":  helper.GetName(lang, row.Category.NameUz, row.Category.NameEn),
			"image": row.Category.Image,
		},
	})
}

func (product *ProductController) UpdatedProduct(ctx *gin.Context) {
	productID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	var body schemas.SchemasProduct
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	if err := product.ProductService.SetProduct(productID, body); err != nil {
		if errors.Is(err, services.ErrBrandNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "brand_not_found"),
			})
			return
		}

		if errors.Is(err, services.ErrCategoryNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "category_not_found"),
			})
			return
		}

		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "product_not_found"),
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "failed_product"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "product_updated"),
	})
}

func (product *ProductController) UpdatedProductField(ctx *gin.Context) {
	productID, err := helper.ParseUintParam(ctx, "id")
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
		"brand_id":       true,
		"category_id":    true,
		"name_en":        true,
		"name_uz":        true,
		"description_en": true,
		"description_uz": true,
	}

	safeFields := make(map[string]interface{})
	for key, value := range fields {
		if allowed[key] {
			safeFields[key] = value
		}
	}

	if err := product.ProductService.SetProductField(productID, safeFields); err != nil {
		switch {
		case errors.Is(err, services.ErrBrandNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": translate.T(ctx, "brand_not_found")})
			return
		case errors.Is(err, services.ErrCategoryNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": translate.T(ctx, "category_not_found")})
			return
		case errors.Is(err, gorm.ErrRecordNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": translate.T(ctx, "product_not_found")})
			return
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": translate.T(ctx, "failed_product")})
			return
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "product_updated"),
	})
}

func (product *ProductController) RemoveProduct(ctx *gin.Context) {
	productID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := product.ProductService.DeleteProduct(productID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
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
		"message": translate.T(ctx, "product_delete"),
	})
}
