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
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BrandController struct {
	BrandService services.BrandService
}

func NewBrandController(brand services.BrandService) *BrandController {
	return &BrandController{BrandService: brand}
}

func (brand *BrandController) Create(ctx *gin.Context) {
	name := ctx.PostForm("name")

	if name == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "name_and_logo_required"),
		})
		return
	}

	file, err := ctx.FormFile("logo")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "logo_required"),
		})
		return
	}

	os.MkdirAll("uploads/brands/", os.ModePerm)

	ext := filepath.Ext(file.Filename)

	now := time.Now()
	filename := fmt.Sprintf("%s%s",
		now.Format("20060102150405"),
		ext,
	)

	uploadPath := "uploads/brands/" + filename

	if err := ctx.SaveUploadedFile(file, uploadPath); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "upload_failed"),
		})
		return
	}

	newBrand := models.Brand{
		Name: name,
		Logo: uploadPath,
	}

	if err := brand.BrandService.CreateBrand(newBrand); err != nil {
		os.Remove(uploadPath)

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "failed_brand"),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": translate.T(ctx, "brand_created"),
	})
}

func (brand *BrandController) AllBrand(ctx *gin.Context) {
	brands, err := brand.BrandService.GetAllBrand()
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "brand_not_found"),
		})
		return
	}

	response := make([]gin.H, 0)

	for _, row := range brands {
		response = append(response, gin.H{
			"id":        row.ID,
			"name":      row.Name,
			"logo":      row.Logo,
			"create_at": row.CreatedAt,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}

func (brand *BrandController) Detail(ctx *gin.Context) {
	brandID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	row, err := brand.BrandService.GetBrandById(brandID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "brand_not_found"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"id":        row.ID,
		"name":      row.Name,
		"logo":      row.Logo,
		"create_at": row.CreatedAt,
	})
}

func (brand *BrandController) UpdatedBrand(ctx *gin.Context) {
	brandID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	name := ctx.PostForm("name")

	var uploadPath string

	file, err := ctx.FormFile("logo")
	if err == nil {
		os.MkdirAll("uploads/brands/", os.ModePerm)

		ext := filepath.Ext(file.Filename)
		filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
		uploadPath = "uploads/brands/" + filename

		if err := ctx.SaveUploadedFile(file, uploadPath); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": translate.T(ctx, "upload_failed"),
			})
			return
		}
	}

	if name == "" || err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "name_and_logo_required"),
		})
		return
	}

	err = brand.BrandService.SetBrand(brandID, name, uploadPath)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "failed_brand"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "brand_successful"),
	})
}

func (brand *BrandController) UpdatedBrandField(ctx *gin.Context) {
	brandID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	updateFields := make(map[string]interface{})

	name := ctx.PostForm("name")
	if name != "" {
		updateFields["name"] = name
	}

	file, err := ctx.FormFile("logo")
	if err == nil {
		os.MkdirAll("uploads/brands/", os.ModePerm)

		ext := filepath.Ext(file.Filename)
		filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
		uploadPath := "uploads/brands/" + filename

		if err := ctx.SaveUploadedFile(file, uploadPath); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": translate.T(ctx, "upload_failed"),
			})
			return
		}

		updateFields["logo"] = uploadPath
	}

	if len(updateFields) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "no_fields_to_update"),
		})
		return
	}

	if err := brand.BrandService.SetBrandField(brandID, updateFields); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "failed_brand"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "brand_successful"),
	})
}

func (brand *BrandController) RemoveBrand(ctx *gin.Context) {
	brandID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := brand.BrandService.DeleteBrand(brandID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "brand_not_found"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "brand_delete"),
	})
}
