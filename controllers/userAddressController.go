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

type UserAddressController struct {
	UserAddressService services.UserAddressService
}

func NewUserAddressController(address services.UserAddressService) *UserAddressController {
	return &UserAddressController{UserAddressService: address}
}

func (address *UserAddressController) Create(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}

	currentUser := user.(models.User)

	var body schemas.SchemasAddress
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	if err := helper.ValidateAddress(
		body.PhoneNumber,
		body.Region,
		body.City,
		body.StreetAddress,
	); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	new_address := models.UserAdress{
		UserID:        currentUser.ID,
		PhoneNumber:   body.PhoneNumber,
		Region:        body.Region,
		City:          body.City,
		StreetAddress: body.StreetAddress,
	}

	if err := address.UserAddressService.CreateAddress(new_address); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "failed_user"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "address_created"),
	})

}

func (address *UserAddressController) MyAddresses(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}

	currentUser := user.(models.User)

	addresses, err := address.UserAddressService.GetUserAddresses(currentUser.ID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "addres_not_found"),
		})
		return
	}

	response := make([]gin.H, 0)

	for _, row := range addresses {
		response = append(response, gin.H{
			"id":             row.ID,
			"phone_number":   row.PhoneNumber,
			"region":         row.Region,
			"city":           row.City,
			"street_address": row.StreetAddress,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}

func (address *UserAddressController) MyAddress(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}

	currentUser := user.(models.User)

	addressID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	add, err := address.UserAddressService.GetUserAddressByID(addressID, currentUser.ID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "addres_not_found"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"id":             add.ID,
		"phone_number":   add.PhoneNumber,
		"region":         add.Region,
		"city":           add.City,
		"street_address": add.StreetAddress,
	})
}

func (address *UserAddressController) UpdateAddress(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}

	currentUser := user.(models.User)

	addressID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	var body schemas.SchemasAddress
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	if err := helper.ValidateAddress(
		body.PhoneNumber,
		body.Region,
		body.City,
		body.StreetAddress,
	); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := address.UserAddressService.SetAddress(addressID, currentUser.ID, body); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "addres_not_found"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "address_update"),
	})
}

func (address *UserAddressController) UpdateAddressField(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}

	currentUser := user.(models.User)

	addressID, err := helper.ParseUintParam(ctx, "id")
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
		"phone_number":   true,
		"region":         true,
		"city":           true,
		"street_address": true,
	}

	safeFields := make(map[string]interface{})
	for key, value := range fields {
		if allowed[key] {
			safeFields[key] = value
		}
	}

	if err := helper.ValidateAddressFiled(safeFields); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := address.UserAddressService.SetAddressFiled(addressID, currentUser.ID, safeFields); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "addres_not_found"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "address_update"),
	})
}

func (address *UserAddressController) RemoveAddress(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}

	currentUser := user.(models.User)

	addressID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := address.UserAddressService.DeleteAddress(addressID, currentUser.ID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "addres_not_found"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "address_delete"),
	})
}
