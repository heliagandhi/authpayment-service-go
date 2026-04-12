package controllers

import (
	"net/http"

	"authpayment-service-go/request"
	"authpayment-service-go/response"
	"authpayment-service-go/services"
	"authpayment-service-go/utils"

	"github.com/gin-gonic/gin"
)

type TopupController struct {
	service *services.TopupService
}

func NewTopupController() *TopupController {
	return &TopupController{
		service: services.NewTopupService(),
	}
}


// Topup Balance
// @Summary Topup consumer balance
// @Tags Wallet
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body request.TopupRequest true "Topup Request"
// @Success 200 {object} response.TopupResponse
// @Router /tranfers-in [post]
func (tc *TopupController) Topup(
	c *gin.Context,
) {
	var req request.TopupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			"invalid request",
		)
		return
	}

	consumerID :=
		c.GetInt("consumer_id")

	topup, err :=
		tc.service.Topup(
			consumerID,
			req.Amount,
			req.PhoneNumber,
		)

	if err != nil {
		utils.ErrorResponse(
			c,
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	resp :=
		response.TopupResponse{
			Amount: topup.Amount,
			Status: topup.Status,
		}

	utils.SuccessResponse(
		c,
		"Tranfers In Successfully",
		resp,
	)
}