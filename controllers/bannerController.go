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

type BannerController struct {
	BannerService services.BannerService
}

func NewBannerController(banner services.BannerService) *BannerController {
	return &BannerController{BannerService: banner}
}

func (banner *BannerController) Create(ctx *gin.Context) {
	titleUz := ctx.PostForm("title_uz")
	titleEn := ctx.PostForm("title_en")
	descriptionEn := ctx.PostForm("description_en")
	descriptionUz := ctx.PostForm("description_en")

	if titleUz == "" || titleEn == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "title_required"),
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
	os.MkdirAll("uploads/banner/", os.ModePerm)
	ext := filepath.Ext(file.Filename)
	now := time.Now()
	filename := fmt.Sprintf("%s%s",
		now.Format("20060102150405"),
		ext,
	)

	uploadPath := "uploads/banner/" + filename
	if err := ctx.SaveUploadedFile(file, uploadPath); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "upload_failed"),
		})
		return
	}

	newBanner := models.Banner{
		TitleUz:       titleUz,
		TitleEn:       titleEn,
		DescriptionUz: descriptionUz,
		DescriptionEn: descriptionEn,
		Image:         uploadPath,
		IsActive:      true,
	}

	if err := banner.BannerService.CreateBanner(newBanner); err != nil {
		os.Remove(uploadPath)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "banner_created"),
	})
}

func (banner *BannerController) AllBanner(ctx *gin.Context) {
	banners, err := banner.BannerService.GetAllBanner()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "database_error",
		})
		return
	}

	if len(banners) == 0 {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "banner_not_found"),
		})
		return
	}

	lang := ctx.DefaultQuery("lang", "en")
	response := make([]gin.H, 0)

	for _, row := range banners {
		response = append(response, gin.H{
			"id":          row.ID,
			"title":       helper.GetName(lang, row.TitleUz, row.TitleEn),
			"description": helper.GetName(lang, row.DescriptionUz, row.DescriptionEn),
			"image":       row.Image,
			"is_active":   row.IsActive,
			"created_at":  row.CreatedAt,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}

func (banner *BannerController) UpdateBannerField(ctx *gin.Context) {
	bannerID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	updateFields := make(map[string]interface{})

	titleUz := ctx.PostForm("title_uz")
	titleEn := ctx.PostForm("title_en")
	descriptionEn := ctx.PostForm("description_en")
	descriptionUz := ctx.PostForm("description_uz")
	is_active := ctx.PostForm("is_active")
	image, err := ctx.FormFile("image")

	if titleUz != "" {
		updateFields["title_uz"] = titleUz
	}
	if titleEn != "" {
		updateFields["title_en"] = titleEn
	}
	if descriptionUz != "" {
		updateFields["description_uz"] = descriptionUz
	}
	if descriptionEn != "" {
		updateFields["description_en"] = descriptionEn
	}
	if is_active != "" {
		b, err := strconv.ParseBool(is_active)
		if err == nil {
			updateFields["is_active"] = b
		}
	}

	if image != nil {
		os.MkdirAll("uploads/banner/", os.ModePerm)
		ext := filepath.Ext(image.Filename)
		filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
		uploadPath := "uploads/banner/" + filename

		if err := ctx.SaveUploadedFile(image, uploadPath); err != nil {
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

	if err := banner.BannerService.SetBannerField(bannerID, updateFields); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "banner_not_found"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "banner_updated"),
	})

}

func (banner *BannerController) RemoveBanner(ctx *gin.Context) {
	bannerID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := banner.BannerService.DeleteBanner(bannerID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "banner_not_found"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "banner_delete"),
	})
}
