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
	"github.com/google/uuid"
)

type PaymentController struct {
	PaymentService services.PaymentService
}

func NewPaymentController(payment services.PaymentService) *PaymentController {
	return &PaymentController{PaymentService: payment}
}

func (payment *PaymentController) Create(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}

	currentUser := user.(models.User)

	var body schemas.SchemasPayment
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	validMethods := map[string]bool{"click": true, "payme": true, "stripe": true}
	if !validMethods[body.Method] {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_payment_method"),
		})
		return
	}

	newPayment := models.Payment{
		UserID:        currentUser.ID,
		OrderID:       body.OrderID,
		Method:        body.Method,
		Status:        "pending",
		TransactionID: uuid.New().String(),
	}

	if err := payment.PaymentService.CreatePayment(newPayment); err != nil {
		if errors.Is(err, services.OrderNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "order_not_found"),
			})
			return
		}

		if errors.Is(err, services.PaymentAlreadyDone) {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "payment_already_done"),
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "payment_created"),
	})
}

func (payment *PaymentController) MyPayment(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": translate.T(ctx, "user_not_fount"),
		})
		return
	}

	currentUser := user.(models.User)

	payments, err := payment.PaymentService.GetAllPaymet(currentUser.ID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "payment_not_found"),
		})
		return
	}

	response := make([]gin.H, 0)

	for _, row := range payments {
		response = append(response, gin.H{
			"id":             row.ID,
			"order_id":       row.OrderID,
			"method":         row.Method,
			"status":         row.Status,
			"amount":         row.Amount,
			"transaction_id": row.TransactionID,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}

func (payment *PaymentController) Detail(ctx *gin.Context) {
	paymentID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	row, err := payment.PaymentService.GetPaymetByID(paymentID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": translate.T(ctx, "payment_not_found"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"id":             row.ID,
		"order_id":       row.OrderID,
		"method":         row.Method,
		"status":         row.Status,
		"amount":         row.Amount,
		"transaction_id": row.TransactionID,
	})
}

func (payment *PaymentController) UpdatePaymentStatus(ctx *gin.Context) {
	paymentID, err := helper.ParseUintParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, err.Error()),
		})
		return
	}

	var body schemas.SchemasStatus
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": translate.T(ctx, "invalid_request"),
		})
		return
	}

	if err := payment.PaymentService.SetPaymentStatus(paymentID, body.Status); err != nil {
		if errors.Is(err, services.PaymentNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": translate.T(ctx, "payment_not_found"),
			})
			return
		}

		if errors.Is(err, services.InvalidPaymentStatus) {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": translate.T(ctx, "invalid_payment_status"),
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": translate.T(ctx, "server_short"),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": translate.T(ctx, "paymet_status_updated"),
	})
}
