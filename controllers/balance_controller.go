package controllers

import (
	"net/http"

	"authpayment-service-go/request"
	"authpayment-service-go/response"
	"authpayment-service-go/services"
	"authpayment-service-go/utils"

	"github.com/gin-gonic/gin"
)

type BalanceController struct {
	service *services.BalanceService
}

func NewBalanceController() *BalanceController {
	return &BalanceController{
		service: services.NewBalanceService(),
	}
}


// Get Balance
// @Summary Get consumer balance
// @Tags Wallet
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body request.BalanceRequest true "Balance Request"
// @Success 200 {object} response.BalanceResponse
// @Router /balance [post]
func (bc *BalanceController) GetBalance(
	c *gin.Context,
) {
	var req request.BalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid Request",
		)
		return
	}

	consumerID :=
		c.GetInt("consumer_id")

	consumer, err :=
		bc.service.GetBalance(
			consumerID,
			req.PhoneNumber,
		)

	if err != nil {
		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	resp :=
		response.BalanceResponse{
			Name:        consumer.Name,
			PhoneNumber: consumer.PhoneNumber,
			Balance:     consumer.Balance,
		}

	utils.SuccessResponse(
		c,
		"Balance Retrieved Successfully",
		resp,
	)
}