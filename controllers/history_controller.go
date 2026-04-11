package controllers

import (
	"net/http"

	"authpayment-service-go/request"
	"authpayment-service-go/response"
	"authpayment-service-go/services"
	"authpayment-service-go/utils"

	"github.com/gin-gonic/gin"
)

type HistoryController struct {
	service *services.HistoryService
}

func NewHistoryController() *HistoryController {
	return &HistoryController{
		service: services.NewHistoryService(),
	}
}


// Get Transaction History
// @Summary Get consumer transaction history
// @Tags Wallet
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body request.HistoryRequest true "History Request"
// @Success 200 {array} response.HistoryItem
// @Router /history [post]
func (hc *HistoryController) GetHistory(
	c *gin.Context,
) {
	var req request.HistoryRequest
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

	histories, err :=
		hc.service.GetHistory(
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

	var resp []response.HistoryItem
	for _, h := range histories {
		resp = append(
			resp,
			response.HistoryItem{
				Type:      h.Type,
				Amount:    h.Amount,
				CreatedAt: h.CreatedAt.Format(
					"2006-01-02 15:04:05",
				),
			},
		)
	}

	utils.SuccessResponse(
		c,
		"history retrieved",
		resp,
	)
}