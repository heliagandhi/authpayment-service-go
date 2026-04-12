package controllers

import (
	"net/http"
	"time"

	"authpayment-service-go/request"
	"authpayment-service-go/response"
	"authpayment-service-go/services"
	"authpayment-service-go/utils"

	"github.com/gin-gonic/gin"
)

type TransactionController struct {
	service *services.TransactionService
}

func NewTransactionController() *TransactionController {
	return &TransactionController{
		service: services.NewTransactionService(),
	}
}

// Create Transaction
// @Summary Initiate transaction
// @Tags Transaction
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body request.CreateTransactionRequest true "Transaction Request"
// @Success 200 {object} response.CreateTransactionResponse
// @Router /transactions [post]
func (tc *TransactionController) Create(
	c *gin.Context,
) {
	var req request.CreateTransactionRequest
	if err :=
		c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid Request",
		)
		return
	}

	consumerID :=
		c.GetInt("consumer_id")

	tx, phoneNumber, err :=
		tc.service.Create(
			consumerID,
			req,
		)

	if err != nil {
		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			err.Error(),
		)

		return
	}

	// log.Println("DB CreatedAt in controller:", tx.CreatedAt, "Location:", tx.CreatedAt.Location())
	// loc, _ := time.LoadLocation("Asia/Jakarta")
	// if err != nil {
	// 	loc = time.UTC
	// }
	resp :=
		response.CreateTransactionResponse{
			ReferenceNo: tx.ReferenceNo,
			Status:      tx.Status,
			Amount:      tx.Amount,
			PhoneNumber: phoneNumber,
			CreatedAt:   tx.CreatedAt.In(utils.JakartaLocation).Format(time.RFC3339Nano),
			ExpiredAt:   tx.ExpiredAt.In(utils.JakartaLocation).Format(time.RFC3339Nano),
			// CreatedAt: tx.CreatedAt.In(loc).Format(time.RFC3339Nano),
			// ExpiredAt: tx.ExpiredAt.In(loc).Format(time.RFC3339Nano),
			// CreatedAt: tx.CreatedAt.Format("2006-01-02 15:04:05"),
			// CreatedAt: tx.CreatedAt.Format(time.RFC3339),
		}

	utils.SuccessResponse(
		c,
		"Transaction Initiated Successfully",
		resp,
	)
}

// Capture Transaction
// @Summary Capture initiated transaction
// @Tags Transaction
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body request.CaptureTransactionRequest true "Capture Request"
// @Success 200 {object} response.CaptureTransactionResponse
// @Router /transactions/capture [post]
func (tc *TransactionController) Capture(
	c *gin.Context,
) {
	var req request.CaptureTransactionRequest
	if err :=
		c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid Request",
		)
		return
	}

	consumerID :=
		c.GetInt("consumer_id")

	tx, phoneNumber, err :=
		tc.service.Capture(
			req,
			consumerID,
		)

	if err != nil {
		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			err.Error(),
		)

		return
	}

	var capturedAtStr string
	if tx.CapturedAt != nil {
		capturedAtStr = tx.CapturedAt.In(utils.JakartaLocation).Format(time.RFC3339Nano)
	}
	// capturedAtStr = tx.CapturedAt.Format(time.RFC3339Nano)

	resp :=
		response.CaptureTransactionResponse{
			ReferenceNo: tx.ReferenceNo,
			Status:      tx.Status,
			Amount:      tx.Amount,
			PhoneNumber: phoneNumber,
			CreatedAt:   tx.CreatedAt.In(utils.JakartaLocation).Format(time.RFC3339Nano),
			CapturedAt:  capturedAtStr,
		}

	utils.SuccessResponse(
		c,
		"Transaction Captured Successfully",
		resp,
	)
}

// Refund Transaction
// @Summary Refund captured transaction
// @Tags Transaction
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body request.RefundTransactionRequest true "Refund Request"
// @Success 200 {object} response.RefundTransactionResponse
// @Router /transactions/refund [post]
func (tc *TransactionController) Refund(
	c *gin.Context,
) {
	var req request.RefundTransactionRequest
	if err :=
		c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid Request",
		)
		return
	}

	consumerID :=
		c.GetInt("consumer_id")

	tx, phone, err :=
		tc.service.Refund(
			req,
			consumerID,
		)

	if err != nil {
		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			err.Error(),
		)

		return
	}

	var refundedAtStr string
	if tx.RefundedAt != nil {
		refundedAtStr = tx.RefundedAt.In(utils.JakartaLocation).Format(time.RFC3339Nano)
	}
	resp :=
		response.RefundTransactionResponse{
			ReferenceNo:    tx.ReferenceNo,
			Status:         tx.Status,
			Amount:         tx.Amount,
			RefundedAmount: tx.RefundedAmount,
			PhoneNumber:    phone,
			CreatedAt: tx.CreatedAt.
				In(utils.JakartaLocation).
				Format(time.RFC3339Nano),
			CapturedAt: tx.CapturedAt.
				In(utils.JakartaLocation).
				Format(time.RFC3339Nano),
			RefundedAt: refundedAtStr,
		}

	utils.SuccessResponse(
		c,
		"Transaction Refunded Successfully",
		resp,
	)
}

// Void Transaction
// @Summary Void initiated transaction
// @Tags Transaction
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body request.VoidTransactionRequest true "Void Request"
// @Success 200 {object} response.VoidTransactionResponse
// @Router /transactions/void [post]
func (tc *TransactionController) Void(
	c *gin.Context,
) {
	var req request.VoidTransactionRequest
	if err :=
		c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid Request",
		)
		return
	}

	consumerID :=
		c.GetInt("consumer_id")

	tx, phoneNumber, err :=
		tc.service.Void(
			req,
			consumerID,
		)

	if err != nil {
		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	var voidedAtStr string
	if tx.VoidedAt != nil {
		voidedAtStr = tx.VoidedAt.In(utils.JakartaLocation).Format(time.RFC3339Nano)
	}
	resp :=
		response.VoidTransactionResponse{
			ReferenceNo: tx.ReferenceNo,
			Status:      tx.Status,
			Amount:      tx.Amount,
			PhoneNumber: phoneNumber,
			VoidAt:      voidedAtStr,
		}

	utils.SuccessResponse(
		c,
		"Transaction Voided Successfully",
		resp,
	)
}

// Inquiry godoc
// @Summary Inquiry Transaction
// @Description Check transaction status by reference number
// @Tags Transaction
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body request.InquiryTransactionRequest true "Inquiry Request"
// @Success 200 {object} response.InquiryTransactionResponse
// @Failure 400 {object} response.ErrorResponse
// @Router /transactions/inquiry [post]
func (tc *TransactionController) Inquiry(
	c *gin.Context,
) {

	var req request.InquiryTransactionRequest

	if err :=
		c.ShouldBindJSON(&req); err != nil {

		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid Request",
		)

		return
	}

	consumerID :=
		c.GetInt("consumer_id")

	tx, phoneNumber, err :=
		tc.service.Inquiry(
			req,
			consumerID,
		)

	if err != nil {

		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			err.Error(),
		)

		return
	}

	var capturedAtStr string
	var refundedAtStr string
	var voidedAtStr string

	if tx.CapturedAt != nil {
		capturedAtStr =
			tx.CapturedAt.
				In(utils.JakartaLocation).
				Format(time.RFC3339Nano)
	}

	if tx.RefundedAt != nil {
		refundedAtStr =
			tx.RefundedAt.
				In(utils.JakartaLocation).
				Format(time.RFC3339Nano)
	}

	if tx.VoidedAt != nil {
		voidedAtStr =
			tx.VoidedAt.
				In(utils.JakartaLocation).
				Format(time.RFC3339Nano)
	}

	resp :=
		response.InquiryTransactionResponse{
			ReferenceNo: tx.ReferenceNo,
			Status:      tx.Status,
			Amount:      tx.Amount,

			PhoneNumber: phoneNumber,

			CreatedAt: tx.CreatedAt.
				In(utils.JakartaLocation).
				Format(time.RFC3339Nano),

			CapturedAt: capturedAtStr,
			RefundedAt: refundedAtStr,
			VoidedAt:   voidedAtStr,
		}

	utils.SuccessResponse(
		c,
		"Transaction Inquiry Successfully",
		resp,
	)
}
