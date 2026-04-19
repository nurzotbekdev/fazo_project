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

type CategoryController struct {
	CategoryService services.CategoryService
}

func NewCategoryController(category services.CategoryService) *CategoryController {
	return &CategoryController{CategoryService: category}
}

func (category *CategoryController) Create(ctx *gin.Context) {
	name_uz := ctx.PostForm("name_uz")
	name_en := ctx.PostForm("name_en")

	if name_uz == "" || name_en == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "nameUz_nameEn_required"),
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

	os.MkdirAll("uploads/category/", os.ModePerm)

	ext := filepath.Ext(file.Filename)

	now := time.Now()
	filename := fmt.Sprintf("%s%s",
		now.Format("20060102150405"),
		ext,
	)

	uploadPath := "uploads/category/" + filename

	if err := ctx.SaveUploadedFile(file, uploadPath); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "upload_failed"),
		})
		return
	}

	newCategory := models.Category{
		NameUz: name_uz,
		NameEn: name_en,
		Image:  uploadPath,
	}

	if err := category.CategoryService.CreateCategory(newCategory); err != nil {
		os.Remove(uploadPath)

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "failed_category"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "category_created"),
	})

}

func (category *CategoryController) AllCategory(ctx *gin.Context) {
	categorys, err := category.CategoryService.GetAllCategory()
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "category_not_found"),
		})
		return
	}

	response := make([]gin.H, 0)
	for _, row := range categorys {
		response = append(response, gin.H{
			"id":        row.ID,
			"name_uz":   row.NameUz,
			"name_en":   row.NameEn,
			"iamge":     row.Image,
			"create_at": row.CreatedAt,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}

func (category *CategoryController) Detail(ctx *gin.Context) {
	categoryID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	row, err := category.CategoryService.GetCategoryById(categoryID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "category_not_found"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"id":        row.ID,
		"name_uz":   row.NameUz,
		"name_en":   row.NameEn,
		"iamge":     row.Image,
		"create_at": row.CreatedAt,
	})
}

func (category *CategoryController) UpdatedCategory(ctx *gin.Context) {
	categoryID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	name_uz := ctx.PostForm("name_uz")
	name_en := ctx.PostForm("name_en")

	var uploadPath string
	file, err := ctx.FormFile("image")
	if err == nil {
		os.MkdirAll("uploads/category/", os.ModePerm)

		ext := filepath.Ext(file.Filename)
		filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
		uploadPath = "uploads/category/" + filename

		if err := ctx.SaveUploadedFile(file, uploadPath); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": translate.T(ctx, "upload_failed"),
			})
			return
		}
	}

	if name_en == "" || name_uz == " " || err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "data_required"),
		})
		return
	}

	err = category.CategoryService.SetCategory(categoryID, name_uz, name_en, uploadPath)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "failed_category_update"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "category_successful"),
	})
}

func (category *CategoryController) UpdatedCategoryField(ctx *gin.Context) {
	categoryID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	updateFields := make(map[string]interface{})

	name_en := ctx.PostForm("name_en")
	if name_en != "" {
		updateFields["name_en"] = name_en
	}

	name_uz := ctx.PostForm("name_uz")
	if name_uz != "" {
		updateFields["name_uz"] = name_uz
	}

	file, err := ctx.FormFile("image")
	if err == nil {
		os.MkdirAll("uploads/category/", os.ModePerm)

		ext := filepath.Ext(file.Filename)
		filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
		uploadPath := "uploads/category/" + filename

		if err := ctx.SaveUploadedFile(file, uploadPath); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": translate.T(ctx, "upload_failed"),
			})
			return
		}

		updateFields["image"] = uploadPath
	}

	if len(updateFields) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "no_fields_to_update"),
		})
		return
	}

	if err := category.CategoryService.SetCategoryField(categoryID, updateFields); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "failed_category"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "category_successful"),
	})
}

func (category *CategoryController) RemoveCategory(ctx *gin.Context) {
	categoryID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := category.CategoryService.DeleteCategory(categoryID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "category_not_found"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "category_delete"),
	})
}
