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
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type UserController struct {
	UserService services.UserService
}

func NewUserController(us services.UserService) *UserController {
	return &UserController{UserService: us}
}

func (uc *UserController) Register(ctx *gin.Context) {
	var body schemas.UserRegister

	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	if err := helper.ValidateUserRegister(
		body.Name,
		body.Surname,
		body.Email,
		body.Password,
	); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	user := models.User{
		Name:     body.Name,
		Surname:  body.Surname,
		Email:    body.Email,
		Password: body.Password,
		Role:     "user",
	}

	if err := uc.UserService.CreateUser(user); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "failed_user"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "user_created"),
	})
}

func (uc *UserController) Login(ctx *gin.Context) {
	var body schemas.UserLogin

	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	if err := helper.ValidateUserLogin(body.Email, body.Password); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	user, err := uc.UserService.SignInUser(body.Email, body.Password)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "email_and_password_short"),
		})
		return
	}

	accessToken, err := helper.GenerateAccessToken(user.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "token_short"),
		})
		return
	}

	refreshToken, err := helper.GenerateRefreshToken(user.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "token_short"),
		})
		return
	}

	err = config.RedisClient.Set(config.Ctx, refreshToken, user.ID, 7*24*time.Hour).Err()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "redis_short"),
		})
		return
	}

	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie("Authorization", accessToken, 1800, "/", "", false, true)
	ctx.SetCookie("RefreshToken", refreshToken, 604800, "/", "", false, true)

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "login_short"),
	})

}

func (uc *UserController) RefreshToken(ctx *gin.Context) {
	refreshToken, err := ctx.Cookie("RefreshToken")
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "refresh_found"),
		})
		return
	}

	userID, err := config.RedisClient.Get(config.Ctx, refreshToken).Result()
	if err == redis.Nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "redis_found"),
		})
		return
	} else if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	newAccessToken, err := uc.UserService.RefreshAccessToken(refreshToken)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	ctx.SetCookie("Authorization", newAccessToken, 1800, "", "", false, true)

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "new_token"),
		"user_id": userID,
	})
}

func (us *UserController) MyProfile(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}

	currentUser := user.(models.User)

	ctx.JSON(http.StatusOK, gin.H{
		"id":         currentUser.ID,
		"name":       currentUser.Name,
		"surname":    currentUser.Surname,
		"email":      currentUser.Email,
		"role":       currentUser.Role,
		"created_at": currentUser.CreatedAt,
		"updated_at": currentUser.UpdatedAt,
	})
}

func (us *UserController) CreateAdmin(ctx *gin.Context) {
	var body schemas.AdminRegister

	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	if err := helper.ValidateAdminRegister(body.Name,
		body.Surname,
		body.Email); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	admin := models.User{
		Name:    body.Name,
		Surname: body.Surname,
		Email:   body.Email,
	}

	if err := us.UserService.CreateAdmin(admin); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "admin_create_failed"),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": translate.T(ctx, "admin_created_success"),
	})

}

func (us *UserController) UpdateUser(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}

	currentUser := user.(models.User)

	var body schemas.UserUpdate
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	if err := helper.ValidateUserUpdate(
		body.Name,
		body.Surname,
		body.Email,
		body.Password,
	); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := us.UserService.PutProfile(currentUser.ID, body); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "user_not_fount"),
			})
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": translate.T(ctx, "server_short"),
			})
		}
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "user_update"),
	})
}

func (us *UserController) UpdateProfileFiled(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}

	currentUser := user.(models.User)

	var fields map[string]interface{}
	if err := ctx.ShouldBindJSON(&fields); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	allowed := map[string]bool{
		"name":     true,
		"surname":  true,
		"email":    true,
		"password": true,
	}

	safeFields := make(map[string]interface{})
	for key, value := range fields {
		if allowed[key] {
			safeFields[key] = value
		}
	}

	if err := helper.ValidateUserUpdate(
		currentUser.Name,
		currentUser.Surname,
		currentUser.Email,
		currentUser.Password,
	); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := us.UserService.PutProfileFiled(currentUser.ID, safeFields); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "user_update"),
	})
}

func (us *UserController) Logout(ctx *gin.Context) {
	refreshToken, err := ctx.Cookie("RefreshToken")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "refresh_found"),
		})
		return
	}

	if err := us.UserService.EndSession(refreshToken); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.SetCookie("Authorization", "", -1, "/", "", false, true)
	ctx.SetCookie("RefreshToken", "", -1, "/", "", false, true)

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "logout_success"),
	})
}

func (uc *UserController) ForgotPassword(ctx *gin.Context) {
	var body schemas.ForgotPassword
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	if err := helper.ValidateForgotPassword(body.Email); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := uc.UserService.SendResetPasswordLink(body.Email); err != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"message": translate.T(ctx, "reset_link_sent"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "reset_link_sent"),
	})
}

func (us *UserController) ResetPassword(ctx *gin.Context) {
	var body schemas.ResetPassword
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	if err := helper.ValidateResetPassword(body.NewPassword); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	if err := us.UserService.ResetPassword(body.Token, body.NewPassword); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "token_invalid"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "password_updated"),
	})
}
