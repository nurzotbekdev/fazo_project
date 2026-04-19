package controllers

import (
	"errors"
	"fazo_api/helper"
	"fazo_api/models"
	"fazo_api/services"
	"fazo_api/translate"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProductImageController struct {
	ProductImageService services.ProductImageService
}

func NewProductImageController(image services.ProductImageService) *ProductImageController {
	return &ProductImageController{ProductImageService: image}
}

func (productImage *ProductImageController) Create(ctx *gin.Context) {
	productVariantIDStr := ctx.PostForm("product_variant_id")
	if productVariantIDStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "variantID_required"),
		})
		return
	}

	productVariantID, err := strconv.ParseUint(productVariantIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "variantID_invalid"),
		})
		return
	}

	file, err := ctx.FormFile("image")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "image_required"),
		})
		return
	}

	os.MkdirAll("uploads/product/", os.ModePerm)
	ext := filepath.Ext(file.Filename)
	now := time.Now()
	filename := fmt.Sprintf("%s%s", now.Format("20060102150405"), ext)
	uploadPath := "uploads/product/" + filename

	if err := ctx.SaveUploadedFile(file, uploadPath); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "upload_failed"),
		})
		return
	}

	newProductImage := models.ProductImage{
		ProductVariantID: uint(productVariantID),
		Image:            uploadPath,
	}

	if err := productImage.ProductImageService.CreateProductImage(newProductImage); err != nil {
		os.Remove(uploadPath)

		if errors.Is(err, services.ErrProductVariantNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "product_variant_not_found"),
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "failed_productImage"),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": translate.T(ctx, "productImage_created"),
	})
}

func (productImage *ProductImageController) AllProductImage(ctx *gin.Context) {
	productImages, err := productImage.ProductImageService.GetAllProductImage()
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "product_image_not_found"),
		})
		return
	}

	response := make([]gin.H, 0)
	for _, row := range productImages {
		response = append(response, gin.H{
			"id":         row.ID,
			"image":      row.Image,
			"sort_order": row.SortOrder,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}

func (productImage *ProductImageController) Detail(ctx *gin.Context) {
	productImageID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	row, err := productImage.ProductImageService.GetProductImageById(productImageID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "product_image_not_found"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"id":         row.ID,
		"image":      row.Image,
		"sort_order": row.SortOrder,
	})
}

func (c *ProductImageController) UpdatedProductImage(ctx *gin.Context) {
	imageID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	productVariantIDStr := ctx.PostForm("product_variant_id")
	if productVariantIDStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "variantID_required"),
		})
		return
	}

	productVariantID, err := strconv.ParseUint(productVariantIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "variantID_invalid"),
		})
		return
	}

	file, err := ctx.FormFile("image")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "image_required"),
		})
		return
	}

	os.MkdirAll("uploads/product/", os.ModePerm)

	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	uploadPath := "uploads/product/" + filename

	if err := ctx.SaveUploadedFile(file, uploadPath); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "upload_failed"),
		})
		return
	}

	err = c.ProductImageService.SetProductImage(
		imageID,
		uint(productVariantID),
		uploadPath,
	)

	if err != nil {
		_ = os.Remove(uploadPath)

		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "product_image_not_found"),
			})
			return
		}

		if errors.Is(err, services.ErrProductVariantNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "product_variant_not_found"),
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "failed_productImage"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "productImage_updated"),
	})
}

func (productImage *ProductImageController) RemoveProductImage(ctx *gin.Context) {
	productImageID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := productImage.ProductImageService.DeleteProductImage(productImageID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "product_image_not_found"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "productImage_delete"),
	})
}
